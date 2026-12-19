import { describe, it, expect } from "vitest";
import {
  descriptionContent,
  experienceLabel,
  sampleDescription,
} from "./vacancy-content";
describe("vacancy content", () => {
  it("keeps literal plain text and counts visible characters", () => {
    expect(descriptionContent("Go < Rust & SQL\nC++").html).toBe(
      "<p>Go &lt; Rust &amp; SQL</p><p>C++</p>",
    );
    expect(descriptionContent("<p><b>🚀</b>&nbsp;  &amp; A</p>").length).toBe(
      5,
    );
  });
  it("does not preserve executable tags, event handlers or URLs", () => {
    const value = descriptionContent(
      '<p style="color:red" onclick="x()">Go<img src=x><script>alert()</script><a href="javascript:x()">!</a><svg><title>ignore</title></svg><iframe>ignore</iframe>&lt;b&gt;</p>',
    );
    expect(value.html).toBe("<p>Go!&lt;b&gt;</p>");
    expect(descriptionContent(value.html).html).toBe(value.html);
  });
  it("keeps the sample and only indexes visible text", () => {
    const parsed = descriptionContent(sampleDescription);
    expect(parsed.html).toBe(sampleDescription);
    expect(parsed.text).toContain("Команда городских доставок");
    expect(parsed.text).not.toContain("blockquote");
  });
  it.each([
    [0, "Без опыта"],
    [1, "От 1 года"],
    [11, "От 11 лет"],
    [21, "От 21 года"],
  ] as const)("formats %d years", (n, label) =>
    expect(experienceLabel(n)).toBe(label),
  );
});

it("isolates page formatting from search and removes actions", () => {
  const page = descriptionContent(
    '<!doctype html><html><head><style>.hero{color:red}</style><meta http-equiv="refresh" content="0"></head><body><main class="hero" onclick="alert(1)">Team &amp; work</main><script>bad</script><form>bad</form><iframe src="https://invalid"></iframe></body></html>',
  );
  expect(page.text).toBe("Team & work");
  expect(page.html).toContain(".hero{color:red}");
  expect(page.html).not.toMatch(/script|bad|onclick|iframe|refresh|form/);
  expect(descriptionContent(page.html).html).toBe(page.html);
});

it("retains HTTPS media and office coordinates, drops unsafe media sources", async () => {
  const { vacancyPage } = await import("./vacancy-page");
  const p = vacancyPage(
    '<section data-office="Офис" data-lat="55" data-lon="49"><video poster="https://example.org/a.jpg"><source src="https://example.org/a.mp4"></video><img src="javascript:bad"><img src="http://example.org/blocked"></section>',
  );
  expect(p.office).toEqual({ name: "Офис", lat: 55, lon: 49 });
  expect(p.media).toBe(true);
  expect(p.html).toContain("https://example.org/a.mp4");
  expect(p.html).not.toMatch(/javascript|blocked/);
  expect(
    vacancyPage('<div data-office="А" data-lat="99" data-lon="0"></div>')
      .office,
  ).toBeUndefined();
});
