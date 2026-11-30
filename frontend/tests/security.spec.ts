import { test, expect } from "@playwright/test";

test("icons match the theme and production CSP allows the interface", async ({
  page,
}) => {
  const violations: string[] = [];
  page.on("console", (message) => {
    if (message.text().includes("Content Security Policy"))
      violations.push(message.text());
  });
  await page.route("**/*", async (route) => {
    if (route.request().resourceType() !== "document") return route.continue();
    const response = await route.fetch();
    await route.fulfill({
      response,
      headers: {
        ...response.headers(),
        "Content-Security-Policy":
          "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'",
      },
    });
  });
  await page.goto("/");
  await expect(page.locator("h1")).toContainText("Uma pergunta.");
  for (const theme of ["dark", "light"]) {
    await page
      .getByRole("button", {
        name: theme === "dark" ? "Ativar modo noturno" : "Ativar modo claro",
      })
      .click();
    await page.reload();
    await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
    const src = await page.locator(".brand img").getAttribute("src");
    await expect(page.locator('link[rel="icon"]')).toHaveAttribute(
      "href",
      src!,
    );
    expect((await page.request.get(src!)).status()).toBe(200);
  }
  await page.getByRole("link", { name: "Criar Enquete", exact: true }).click();
  await page.route("**/api/polls", (route) =>
    route.fulfill({
      status: 429,
      contentType: "application/json",
      headers: { "Retry-After": "60" },
      body: JSON.stringify({
        error: { code: "too_many_requests", message: "rate limited" },
      }),
    }),
  );
  await page.getByLabel("Qual é a pergunta?").fill("Segurança");
  await page.getByRole("textbox", { name: "Opção 1", exact: true }).fill("A");
  await page.getByRole("textbox", { name: "Opção 2", exact: true }).fill("B");
  await page
    .getByRole("button", { name: "Criar enquete", exact: true })
    .click();
  await expect(page.getByRole("alert")).toContainText("Muitas requisições");
  await page.getByRole("button", { name: "Idioma: Português" }).click();
  await page
    .getByRole("menuitemradio", { name: "English", exact: true })
    .click();
  await expect(page.getByRole("alert")).toContainText("Too many requests");
  expect(violations).toEqual([]);
});
