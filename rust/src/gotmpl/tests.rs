use super::*;

fn render(src: &str, data: V) -> String {
    Templates::parse_files(&[("t".into(), src.into())]).unwrap().render("t", &data).unwrap()
}

#[test]
fn escapes_like_html_template() {
    let d = V::map().set("N", "<b>a&'\"+</b>").set("U", "javascript:alert(1)").set("Q", "a b&c");
    assert_eq!(render("<p>{{.N}}</p>", d.clone()), "<p>&lt;b&gt;a&amp;&#39;&#34;&#43;&lt;/b&gt;</p>");
    assert_eq!(render(r#"<a href="{{.U}}">"#, d.clone()), r##"<a href="#ZgotmplZ">"##);
    assert_eq!(render(r#"<a href="/s?q={{.Q}}">"#, d.clone()), r#"<a href="/s?q=a%20b%26c">"#);
    assert_eq!(render(r#"<a href="/x/{{.Q}}">"#, d.clone()), r#"<a href="/x/a%20b&amp;c">"#);
    assert_eq!(render(r#"<div style="width: {{.W}}%">"#, V::map().set("W", 40i64)), r#"<div style="width: 40%">"#);
    assert_eq!(render(r#"<div data-n="{{.N}}">"#, d), r#"<div data-n="&lt;b&gt;a&amp;&#39;&#34;&#43;&lt;/b&gt;">"#);
}

#[test]
fn control_flow_and_functions() {
    let d = V::map().set("L", vec![V::from("a"), V::from("b")]).set("C", "EUR").set("P", Decimal::new(12345, 3));
    assert_eq!(render("{{range $i, $v := .L}}{{$i}}={{$v}};{{else}}none{{end}}", d.clone()), "0=a;1=b;");
    assert_eq!(render("{{- if eq .C \"USD\" }}u{{ else if eq .C \"EUR\" }}e{{ else }}x{{ end -}}", d.clone()), "e");
    assert_eq!(render("{{ .P.StringFixed 2 }} {{ printf \"%.2f\" 1.005 }} {{ len .L }}", d.clone()), "12.35 1.00 2");
    assert_eq!(render("{{ $x := 1 }}{{ if true }}{{ $x = 2 }}{{ end }}{{ $x }}", d.clone()), "2");
    assert_eq!(render("{{ define \"p\" }}[{{ . }}]{{ end }}{{ template \"p\" .C }}", d), "[EUR]");
}

#[test]
fn parses_every_app_template() {
    let t = Templates::load_dir(concat!(env!("CARGO_MANIFEST_DIR"), "/../templates")).unwrap();
    assert!(t.defs.len() > 20);
}
