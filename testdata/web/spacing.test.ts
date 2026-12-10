/**
 * The web kit's Chinese spacing (web/spacing.ts), as the workspace spec module-kit/web-text states it.
 *
 *   node --test testdata/web/spacing.test.ts
 */
import assert from "node:assert/strict";
import { test } from "node:test";
import { spaced } from "../../web/spacing.ts";

test("a Latin name inside Chinese gets a space each side", () => {
	assert.equal(spaced("由{name}负责", { name: "sample-member" }), "由 sample-member 负责");
});

test("a Chinese name gets none", () => {
	assert.equal(spaced("由{name}负责", { name: "梅" }), "由梅负责");
});

test("none next to Chinese punctuation or at the ends", () => {
	assert.equal(spaced("{name}停下未处理：{title}", { name: "Builder", title: "Refund limit" }), "Builder 停下未处理：Refund limit");
});

test("none where the template already has a space, and digits count as Latin", () => {
	assert.equal(spaced("{name} 回答了", { name: "Mei" }), "Mei 回答了");
	assert.equal(spaced("第{n}个", { n: 3 }), "第 3 个");
});

test("a mixed value spaces only the side that is Latin", () => {
	assert.equal(spaced("交给{name}处理", { name: "梅 Li" }), "交给梅 Li 处理");
});

test("English and missing values are unchanged", () => {
	assert.equal(spaced("with {name}", { name: "sample-member" }, false), "with sample-member");
	assert.equal(spaced("由{name}负责", {}), "由{name}负责");
});
