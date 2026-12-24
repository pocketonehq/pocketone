// Seven npm packages doing their usual work. As with std/cases.cjs, Node wrote cases.golden.
"use strict"
const out = globalThis.__print ?? ((s) => console.log(s))
const util = require("util")
const t = (name, f) => {
	let r
	try { r = f() } catch (e) { r = "throws " + e.name + ": " + e.message }
	out(name + ": " + (typeof r === "string" ? r : util.inspect(r, { depth: 6 })))
}

const uuid = require("uuid")
t("uuid", () => {
	const v5 = uuid.v5("hello.example.com", uuid.v5.DNS)
	return [v5, uuid.v3("x", uuid.v3.URL), uuid.validate(uuid.v4()), uuid.version(uuid.v7()), uuid.version(uuid.v1()), uuid.stringify(uuid.parse(v5)) === v5, uuid.v4() !== uuid.v4()]
})

const { nanoid, customAlphabet } = require("nanoid")
t("nanoid", () => [nanoid().length, nanoid(5).length, /^[ab]{8}$/.test(customAlphabet("ab", 8)()), new Set(Array.from({ length: 500 }, () => nanoid())).size])

const Joi = require("joi")
const schema = Joi.object({
	name: Joi.string().trim().min(2).required(), email: Joi.string().email(), age: Joi.number().integer().min(0), site: Joi.string().uri(),
	tags: Joi.array().items(Joi.string()).unique(), when: Joi.date().iso(), ip: Joi.string().ip(), id: Joi.string().guid(),
	kind: Joi.string().valid("a", "b").default("a"), extra: Joi.when("kind", { is: "b", then: Joi.required(), otherwise: Joi.forbidden() }),
}).with("age", "name")
t("joi ok", () => schema.validate({ name: " Ben ", email: "ben@example.com", age: "42", site: "https://example.com/x", tags: ["a", "b"], when: "2026-12-23T00:00:00Z", ip: "10.0.0.1", id: "550e8400-e29b-41d4-a716-446655440000" }))
t("joi bad", () => schema.validate({ name: "B", email: "nope", age: -1.5, site: "x", tags: ["a", "a"], when: "x", ip: "1.2.3", kind: "b", more: 1 }, { abortEarly: false }).error.details.map((d) => d.message))
t("joi attempt", () => Joi.attempt("x", Joi.number()))

const md = require("markdown-it")({ html: true, linkify: true, typographer: true })
t("markdown-it", () => md.render("# Hi *there*\n\n- a\n- b `c`\n\n> \"quoted\" -- https://example.com/ä?b=ü\n\n| a | b |\n|--|:-:|\n| 1 | 2 |\n\n```js\nconst a = 1 < 2\n```\n[x](http://münchen.de/a%20b \"t\") &copy; ~~no~~ 😀\n"))

const yaml = require("js-yaml")
t("js-yaml", () => {
	const v = yaml.load("a: 1\nb: [x, 2.5, true, null]\nc: &r\n  d: 2026-12-23\n  e: |\n    two\n    lines\nf: *r\nh: 0x1F\n")
	return [v, yaml.dump({ list: [1, { a: "é: x" }], text: "a\nb\n", none: null, date: new Date(0) }), yaml.loadAll("---\na\n---\nb\n")]
})
t("js-yaml bad", () => yaml.load("a: [1, 2\nb: 3"))

const matter = require("gray-matter")
t("gray-matter", () => {
	const m = matter("---\ntitle: Hello\ntags: [a, b]\n---\nSome *body*\n<!-- more -->\nrest\n", { excerpt: true, excerpt_separator: "<!-- more -->" })
	return [m.data, m.content, m.excerpt, m.stringify({ title: "New" }), matter('---json\n{"a": 1}\n---\nx').data, Buffer.isBuffer(m.orig)]
})

const mime = require("mime-types")
t("mime-types", () => [mime.lookup("a/b.json"), mime.lookup(".md"), mime.lookup("x.unknownext"), mime.contentType("a.html"), mime.extension("image/png"), mime.charset("text/plain")])
