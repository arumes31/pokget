//! Go: source/registry.go and image_hosts.go.
use super::HttpOptions;
use crate::catalog::Provider;
use std::collections::HashMap;

pub fn default_providers(options: &HttpOptions, language: &str, _max_weiss_pages: i64) -> Vec<Box<dyn Provider>> {
    vec![Box::new(super::tcgdex::TcgdexProvider { http: options.clone(), base_url: String::new(), language: language.into() })]
}

/// The exact HTTPS hostnames each source's images may come from (redirects included).
pub fn default_image_hosts() -> HashMap<String, Vec<String>> {
    let table: &[(&str, &[&str])] = &[
        ("tcgdex", &["assets.tcgdex.net"]),
        ("scryfall", &["cards.scryfall.io"]),
        ("onepiece_official", &["en.onepiece-cardgame.com"]),
        ("lorcanajson", &["api.lorcana.ravensburger.com"]),
        ("weiss_official", &["en.ws-tcg.com", "ws-tcg.com", "www.ws-tcg.com"]),
        ("ygoprodeck", &["images.ygoprodeck.com"]),
        ("swudb", &["cdn.swu-db.com"]),
        ("fabcube", &["storage.googleapis.com"]),
        ("digimoncardio", &["images.digimoncard.io"]),
        ("gatcg", &["api.gatcg.com"]),
        ("altered", &["cdn.alteredcore.org", "altered-prod-eu.s3.amazonaws.com", "img.altered-db.com"]),
        ("sorcery", &["d27a44hjr9gen3.cloudfront.net", "fourcores-home.netlify.app", "sorcerytcg.com", "curiosa.io"]),
        ("dbs_official", &["www.dbs-cardgame.com", "dbs-cardgame.com"]),
        ("dbs_fusion_world_official", &["www.dbs-cardgame.com", "dbs-cardgame.com", "www.dbs-fusionworld.com", "dbs-fusionworld.com"]),
        ("unionarena_official", &["www.unionarena-tcg.com", "unionarena-tcg.com"]),
        ("gundam_official", &["www.gundam-gcg.com", "gundam-gcg.com", "images.gundam-tcg.com"]),
        ("battlespirits_official", &["battlespirits-saga.com", "www.battlespirits-saga.com"]),
        ("wowtcg", &["wow.tcgbrowser.com", "tcgbrowser.com", "tcgplayer-cdn.tcgplayer.com"]),
        ("fftcg", &["fftcg.cdn.sewest.net", "fftcg.square-enix-games.com"]),
        ("shadowverse_evolve", &["en.shadowverse-evolve.com", "shadowverse-evolve.com"]),
        ("godzilla", &["en.godzilla-cardgame.com", "godzilla-cardgame.com", "godzillatcg-images.s3.amazonaws.com"]),
        ("universus", &["uvsultra.online", "www.uvsultra.online"]),
        ("cardfight_vanguard", &["en.cf-vanguard.com", "cf-vanguard.com"]),
        ("hololive", &["hololive-official-cardgame.com", "www.hololive-official-cardgame.com"]),
        ("duel_masters", &["tcgplayer-cdn.tcgplayer.com"]),
        ("cookierun_braverse", &["tcgplayer-cdn.tcgplayer.com"]),
        ("force_of_will", &["tcgplayer-cdn.tcgplayer.com"]),
        ("wixoss", &["tcgplayer-cdn.tcgplayer.com"]),
        ("alpha_clash", &["tcgplayer-cdn.tcgplayer.com"]),
        ("riftbound", &["tcgplayer-cdn.tcgplayer.com"]),
    ];
    table.iter().map(|(k, v)| (k.to_string(), v.iter().map(|h| h.to_string()).collect())).collect()
}
