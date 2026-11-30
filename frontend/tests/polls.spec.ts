import { test, expect, type Page } from "@playwright/test";

async function createText(page: Page) {
  await page.goto("/create");
  await page
    .getByLabel("Qual é a pergunta?")
    .fill("Onde vamos jantar na sexta?");
  await page
    .getByRole("textbox", { name: "Opção 1", exact: true })
    .fill("Pizza");
  await page
    .getByRole("textbox", { name: "Opção 2", exact: true })
    .fill("Sushi");
  await page
    .getByRole("button", { name: "Criar enquete", exact: true })
    .click();
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await expect(
    page.getByRole("textbox", { name: "Link de votação", exact: true }),
  ).toBeVisible();
  const link = await page
    .getByRole("textbox", { name: "Link de votação", exact: true })
    .inputValue();
  const id = link.split("/").pop()!;
  const token = await page.evaluate(
    (id) => sessionStorage.getItem(`pollfy:admin:${id}`)!,
    id,
  );
  return { id, token, link };
}

test("create, vote, edit, monitor, close and publicly view real PostgreSQL results", async ({
  page,
  browser,
}) => {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  const { id, token, link } = await createText(page);
  await expect(page).not.toHaveURL(/#token/);
  for (const width of [320, 390, 768, 1024, 1440]) {
    await page.setViewportSize({ width, height: 900 });
    await expect
      .poll(() =>
        page.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
      )
      .toBe(true);
  }
  const restoredContext = await browser.newContext();
  const restored = await restoredContext.newPage();
  await restored.goto(`${link}/admin#token=${token}`);
  await expect(restored.getByRole("heading", { level: 1 })).toBeVisible();
  await expect(restored).not.toHaveURL(/#token/);
  await restored.reload();
  await expect(restored.getByRole("heading", { level: 1 })).toBeVisible();
  await restoredContext.close();
  const voter = await browser.newContext();
  const voting = await voter.newPage();
  await voting.goto(link);
  await voting.setViewportSize({ width: 390, height: 844 });
  await expect
    .poll(() =>
      voting.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
    )
    .toBe(true);
  await expect(
    voting.getByRole("button", { name: "Resultados", exact: true }),
  ).toHaveCount(0);
  await voting.getByRole("radio").first().check();
  await voting.getByRole("button", { name: "Votar", exact: true }).click();
  await expect(
    voting.getByRole("button", { name: "Voto registrado", exact: true }),
  ).toBeVisible();
  await voting
    .getByRole("button", { name: "Ver resultados", exact: true })
    .click();
  await expect(voting.locator(".count-label")).toHaveText("1 voto");
  await voting.getByRole("button", { name: "Seu voto", exact: true }).click();
  await voting.getByRole("radio").nth(1).check();
  await voting
    .getByRole("button", { name: "Salvar alteração", exact: true })
    .click();
  await expect(
    voting.getByRole("button", { name: "Voto registrado", exact: true }),
  ).toBeVisible();
  const data = await (
    await page.request.get(`/api/polls/${id}/results`, {
      headers: { Authorization: `Bearer ${token}` },
    })
  ).json();
  expect(data.total).toBe(1);
  expect(data.options.map((o: { count: number }) => o.count)).toEqual([0, 1]);
  await voting.reload();
  await expect(voting.getByRole("radio").nth(1)).toBeChecked();
  await page
    .getByRole("button", { name: "Atualizar resultados", exact: true })
    .click();
  await expect(page.locator(".count-label")).toHaveText("1 voto");
  await page.getByRole("button", { name: "Opções", exact: true }).click();
  await page
    .getByRole("menuitem", { name: "Compartilhar", exact: true })
    .focus();
  await page.keyboard.press("ArrowRight");
  await expect(
    page.getByRole("menu", { name: "Compartilhar enquete" }),
  ).toBeVisible();
  await page.keyboard.press("Escape");
  await page.keyboard.press("Escape");
  await expect(
    page.getByRole("button", { name: "Opções", exact: true }),
  ).toBeFocused();
  await page
    .getByRole("button", { name: "Encerrar votação", exact: true })
    .click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Encerrar votação", exact: true })
    .click();
  await expect(page.locator(".poll-status")).toHaveText("Votação encerrada");
  const outsider = await browser.newContext();
  const publicPage = await outsider.newPage();
  await publicPage.goto(link);
  await expect(publicPage.locator(".count-label")).toHaveText("1 voto");
  await expect(publicPage.getByRole("radio")).toHaveCount(0);
  await voting.goto(`/p/${id}/admin#token=${"x".repeat(43)}`);
  await expect(
    voting.getByRole("heading", { name: "Acesso do criador." }),
  ).toBeVisible();
  expect(errors).toEqual([]);
  await voter.close();
  await outsider.close();
});

test("schedule form, named repeated responses, timezone and deadline", async ({
  page,
  browser,
}) => {
  await page.goto("/create");
  await page.getByLabel("Qual é a pergunta?").fill("Quando vamos nos reunir?");
  await page.getByRole("button", { name: "Horários", exact: true }).click();
  await page.locator("#date-0").fill("2030-02-01");
  await page.locator("#option-0").fill("15:00");
  await page
    .getByRole("button", { name: "Adicionar horário de fim" })
    .first()
    .click();
  await page.locator("#end-0").fill("18:00");
  await page.locator("#date-1").fill("2030-02-02");
  await page.locator("#option-1").fill("15:00");
  await page.locator(".settings summary").click();
  await page.getByRole("switch", { name: /Votação anônima/ }).uncheck();
  await page
    .getByRole("switch", { name: /Permitir respostas repetidas/ })
    .check();
  await page.getByRole("switch", { name: /Definir um prazo/ }).check();
  await page.locator("#deadline").fill("2030-01-31T18:00");
  await page
    .getByRole("button", { name: "Criar enquete", exact: true })
    .click();
  const linkField = page.getByRole("textbox", {
    name: "Link de votação",
    exact: true,
  });
  await expect(linkField).toBeVisible();
  const link = await linkField.inputValue();
  const context = await browser.newContext();
  const voter = await context.newPage();
  await voter.goto(link);
  await expect(voter.getByText("Horário de São Paulo")).toBeVisible();
  await voter.getByRole("radio").first().check();
  await voter.getByLabel("Seu nome", { exact: true }).fill("Alex");
  await voter.getByRole("button", { name: "Votar", exact: true }).click();
  await expect(
    voter.getByRole("button", { name: "Voto registrado", exact: true }),
  ).toBeVisible();
  await voter
    .getByRole("button", { name: "Enviar outra resposta", exact: true })
    .click();
  await voter.getByRole("radio").first().check();
  await voter.getByRole("button", { name: "Votar", exact: true }).click();
  await expect(
    voter.getByRole("button", { name: "Voto registrado", exact: true }),
  ).toBeVisible();
  await voter
    .getByRole("button", { name: "Ver resultados", exact: true })
    .click();
  await expect(voter.locator(".count-label")).toHaveText("2 votos");
  await voter.locator(".result-bottom summary").click();
  await expect(voter.locator(".result-bottom li")).toHaveText(["Alex", "Alex"]);
  await context.close();
});

test("validation and failed submission never show a successful vote", async ({
  page,
}) => {
  await page.goto("/create");
  await page
    .getByRole("button", { name: "Criar enquete", exact: true })
    .click();
  await expect(page.getByText("Escreva a pergunta da enquete.")).toBeVisible();
  await expect(page.getByLabel("Qual é a pergunta?")).toBeFocused();
  const { link } = await createText(page);
  await page.goto(link);
  await page.getByRole("radio").first().check();
  await page.route("**/votes", (route) =>
    route.fulfill({
      status: 503,
      contentType: "application/json",
      body: JSON.stringify({
        error: {
          code: "unavailable",
          message: "Tente novamente em instantes.",
        },
      }),
    }),
  );
  await page.getByRole("button", { name: "Votar", exact: true }).click();
  await expect(page.getByRole("alert")).toContainText(
    "Não foi possível concluir. Tente novamente.",
  );
  await expect(
    page.getByRole("button", { name: "Voto registrado" }),
  ).toHaveCount(0);
  await expect(page.getByRole("radio").first()).toBeChecked();
});

test("mobile layout, theme persistence and reduced-motion tokens", async ({
  page,
}) => {
  await page.goto("/create");
  for (const width of [320, 390, 768, 1024, 1440]) {
    await page.setViewportSize({ width, height: 900 });
    await expect
      .poll(() =>
        page.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
      )
      .toBe(true);
  }
  await page.getByRole("button", { name: "Ativar modo noturno" }).click();
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.getByRole("button", { name: "Horários", exact: true }).click();
  expect(
    await page
      .locator(".tabs-pill")
      .evaluate((el) => getComputedStyle(el).transitionDuration),
  ).toBe("0s");
  await page.setViewportSize({ width: 320, height: 844 });
  await expect
    .poll(() =>
      page.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
    )
    .toBe(true);
});

test("expiry becomes public and disables voting", async ({ page, request }) => {
  const response = await request.post("/api/polls", {
    data: {
      question: "Prazo curto",
      type: "text",
      expires_at: new Date(Date.now() + 3000).toISOString(),
      options: [{ text: "A" }, { text: "B" }],
    },
  });
  expect(response.status()).toBe(201);
  const poll = await response.json();
  await page.goto(`/p/${poll.id}`);
  await expect(page.locator(".poll-status")).toHaveText("Prazo encerrado", {
    timeout: 15000,
  });
  await expect(page.getByRole("radio")).toHaveCount(0);
  await expect(page.getByText("Nenhum voto ainda")).toBeVisible();
});
