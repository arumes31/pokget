//! internal/service/price.go. The scrapers themselves are not ported: TCGplayer
//! needs a headless browser (chromedp) and Cardmarket answers server traffic with
//! Cloudflare 403s. The "*" chain therefore always fails with [`UNAVAILABLE`].
//! The pure helpers are ported so the handlers (condition multipliers) and a
//! later scraper port can use them.
#![allow(dead_code)] // the helpers wait for the scraper port and the portfolio handlers
use super::{normalize_game, query_escape};
use crate::{handlers::pages::path_escape, models::Card};

pub const UNAVAILABLE: &str = "price scraper unavailable: the TCGplayer and Cardmarket scrapers are not ported to the Rust build";

/// ScraperPriceClient.FetchPriceContext without the scrapers: the same WARN line and
/// the same errors.Join(cardmarket, tcgplayer) text Go produces for unsupported games;
/// supported games get [`UNAVAILABLE`] where Go would report a network error.
pub fn fetch_error(card: &Card) -> String {
    let tcg = tcgplayer_product(&card.game).err().unwrap_or_else(|| UNAVAILABLE.to_string());
    crate::log::warn("Scraper: TCGPlayer scrape failed", &[("card", &card.name), ("error", &tcg)]);
    let cm = cardmarket_game_segment(&card.game).err().unwrap_or_else(|| UNAVAILABLE.to_string());
    format!("{cm}\n{tcg}")
}

/// parseCardmarketPrice: German locale ("1.234,56 €").
pub fn parse_cardmarket_price(text: &str) -> Result<f64, String> {
    let mut cleaned: String = text.chars().filter(|r| r.is_ascii_digit() || *r == '.' || *r == ',').collect();
    if cleaned.contains(',') {
        cleaned = cleaned.replace('.', "").replace(',', ".");
    } else if is_german_thousands_dot(&cleaned) {
        cleaned = cleaned.replace('.', "");
    }
    if cleaned.is_empty() {
        return Err(format!("no numeric price found in {text:?}"));
    }
    cleaned.parse::<f64>().map_err(|_| format!("strconv.ParseFloat: parsing {cleaned:?}: invalid syntax"))
}

fn is_german_thousands_dot(s: &str) -> bool {
    let b = s.as_bytes();
    let digits = |x: &[u8]| x.iter().all(u8::is_ascii_digit);
    (0..b.len()).any(|i| {
        if b[i] != b'.' {
            return false;
        }
        let rest = &b[i + 1..];
        (rest.len() == 3 && digits(rest)) || (rest.len() > 3 && digits(&rest[..3]) && (rest[3] == b'.' || rest[3] == b','))
    })
}

/// cardmarketProductURL: cards without a set fall back to the search page.
pub fn cardmarket_product_url(base_url: &str, game_segment: &str, card: &Card) -> String {
    let base = base_url.trim_end_matches('/');
    let name = card.name.trim();
    let set = card.set.trim();
    if set.is_empty() {
        return format!("{base}/en/{game_segment}/Products/Search?searchString={}", query_escape(name));
    }
    format!("{base}/en/{game_segment}/Products/Singles/{}/{}", path_escape(&set.replace(' ', "-")), path_escape(&name.replace(' ', "-")))
}

/// tcgPlayerQueries: precise search first, then broader ones.
pub fn tcgplayer_queries(card: &Card) -> Vec<String> {
    let name = card.name.trim();
    if name.is_empty() {
        return Vec::new();
    }
    let (code, number) = (card.set_code.trim(), card.collector_number.trim());
    let mut q = Vec::new();
    if !code.is_empty() && !number.is_empty() {
        q.push(format!("{name} {code} {number}"));
    }
    if !code.is_empty() {
        q.push(format!("{name} {code}"));
    }
    q.push(name.to_string());
    q
}

/// cardmarketGameSegment.
pub fn cardmarket_game_segment(game: &str) -> Result<&'static str, String> {
    Ok(match normalize_game(game).as_str() {
        "pokemon" => "Pokemon",
        "magic" => "Magic",
        "one_piece" => "OnePiece",
        "lorcana" => "Lorcana",
        "weiss_schwarz" => "WeissSchwarz",
        "yugioh" => "YuGiOh",
        _ => return Err(format!("unsupported game for Cardmarket scrape: {game}")),
    })
}

/// tcgPlayerProduct.
pub fn tcgplayer_product(game: &str) -> Result<&'static str, String> {
    Ok(match normalize_game(game).as_str() {
        "pokemon" => "pokemon",
        "magic" => "magic",
        "one_piece" => "one-piece-card-game",
        "lorcana" => "lorcana",
        "weiss_schwarz" => "weiss-schwarz",
        "yugioh" => "yugioh",
        _ => return Err(format!("unsupported game for TCGplayer scrape: {game}")),
    })
}

/// applyConditionMultiplier (every PriceClient's ApplyMultiplier): None = the default table.
pub fn apply_condition_multiplier(price: f64, condition: &str, multipliers: Option<&[(&str, f64)]>) -> f64 {
    const DEFAULT: &[(&str, f64)] = &[("NM", 1.0), ("LP", 0.9), ("MP", 0.7), ("HP", 0.5), ("DMG", 0.3)];
    match multipliers.unwrap_or(DEFAULT).iter().find(|(c, _)| *c == condition) {
        Some((_, m)) => price * m,
        None => price,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn game_mappings() {
        for (game, cm, tp) in [("Pokémon", "Pokemon", "pokemon"), ("mtg", "Magic", "magic"), ("one_piece", "OnePiece", "one-piece-card-game"), ("Weiss Schwarz", "WeissSchwarz", "weiss-schwarz"), ("lorcana", "Lorcana", "lorcana"), ("Yu-Gi-Oh!", "YuGiOh", "yugioh")] {
            assert_eq!(cardmarket_game_segment(game).unwrap(), cm, "{game}");
            assert_eq!(tcgplayer_product(game).unwrap(), tp, "{game}");
        }
        assert!(cardmarket_game_segment("").is_err());
    }

    #[test]
    fn parse_cardmarket_price_table() {
        for (input, want) in [("12,34 €", 12.34), ("0,30 €", 0.30), ("10,00 €", 10.0), ("1.234,56 €", 1234.56), ("1.000.000,00 €", 1000000.0), ("5,99", 5.99), ("  7,50 € ", 7.50), ("3,20\u{A0}€", 3.20), ("1.234 €", 1234.0), ("12.345 €", 12345.0)] {
            assert_eq!(parse_cardmarket_price(input).unwrap(), want, "{input}");
        }
        assert!(parse_cardmarket_price("invalid").is_err());
        assert!(parse_cardmarket_price("").is_err());
    }

    #[test]
    fn cardmarket_product_url_handles_missing_set() {
        let c = Card { name: "Charizard".into(), set: "Base Set".into(), ..Default::default() };
        assert_eq!(cardmarket_product_url("https://www.cardmarket.com/", "Pokemon", &c), "https://www.cardmarket.com/en/Pokemon/Products/Singles/Base-Set/Charizard");
        let c = Card { name: "Charizard".into(), ..Default::default() };
        assert_eq!(cardmarket_product_url("https://www.cardmarket.com", "Pokemon", &c), "https://www.cardmarket.com/en/Pokemon/Products/Search?searchString=Charizard");
    }

    #[test]
    fn tcgplayer_queries_prefer_precise_search() {
        let c = Card { name: "Charizard".into(), set_code: "BS".into(), collector_number: "4".into(), ..Default::default() };
        assert_eq!(tcgplayer_queries(&c), vec!["Charizard BS 4", "Charizard BS", "Charizard"]);
        assert_eq!(tcgplayer_queries(&Card { name: "Charizard".into(), ..Default::default() }), vec!["Charizard"]);
        assert!(tcgplayer_queries(&Card::default()).is_empty());
    }

    #[test]
    fn fetch_error_joins_like_go() {
        let c = Card { name: "X".into(), game: "alpha_clash".into(), ..Default::default() };
        assert_eq!(fetch_error(&c), "unsupported game for Cardmarket scrape: alpha_clash\nunsupported game for TCGplayer scrape: alpha_clash");
    }

    #[test]
    fn condition_multipliers() {
        assert_eq!(apply_condition_multiplier(10.0, "LP", None), 9.0);
        assert_eq!(apply_condition_multiplier(10.0, "XX", None), 10.0);
        assert_eq!(apply_condition_multiplier(10.0, "NM", Some(&[("NM", 2.0)])), 20.0);
    }
}
