import { test, expect, type Page } from "@playwright/test";
async function language(page: Page, label: "English" | "Português") {
  await page.getByRole("button", { name: /^(Idioma|Language):/ }).click();
  await page.getByRole("menuitemradio", { name: label, exact: true }).click();
}
for (const width of [390, 1440]) {
  test(`schedule, language persistence and all three views at ${width}px`, async ({
    browser,
  }, testInfo) => {
    const context = await browser.newContext({
      baseURL: process.env.E2E_BASE_URL || "http://127.0.0.1:5173",
      viewport: { width, height: 900 },
      timezoneId: "Asia/Tokyo",
    });
    const page = await context.newPage();
    const errors: string[] = [];
    page.on("pageerror", (e) => errors.push(e.message));
    await page.goto("/create");
    await expect(page.locator("html")).toHaveAttribute("lang", "pt-BR");
    await expect(page.getByText("Sem cadastro", { exact: true })).toHaveCount(
      0,
    );
    await page
      .getByLabel("Qual é a pergunta?")
      .fill("Reunião de São Paulo: ação e integração?");
    await page.getByRole("button", { name: "Horários", exact: true }).click();
    await page.locator("#date-0").fill("2030-11-29");
    await page.locator("#option-0").pressSequentially("1500");
    await expect(page.locator("#option-0")).toHaveValue("15:00");
    await page.locator("#date-1").fill("2030-11-29");
    await page.locator("#option-1").fill("23:00");
    await page
      .getByRole("button", { name: "Adicionar horário de fim" })
      .nth(1)
      .click();
    await expect(page.locator("#end-date-1")).toHaveValue("2030-11-29");
    await page.locator("#end-date-1").fill("2030-11-30");
    await page.locator("#end-1").fill("02:00");
    await expect(page.locator(".preview-options")).toContainText(
      "29/11, 23h–30/11, 2h",
    );
    await page
      .getByRole("button", { name: "Adicionar horário de fim" })
      .first()
      .click();
    await page.locator("#end-0").fill("18:00");
    await expect(page.locator(".preview-options")).toContainText(
      "29/11, 15h–18h",
    );
    await page
      .getByRole("button", { name: "Remover horário de fim" })
      .first()
      .click();
    await expect(page.locator("#end-0")).toHaveCount(0);
    await page.locator(".settings summary").click();
    await expect(page.locator("#timezone")).toHaveValue("America/Sao_Paulo");
    await page.locator("#timezone").selectOption("America/New_York");
    await expect(page.locator(".timezone-note")).toHaveText(
      "Horário de Nova York",
    );
    await page.waitForTimeout(1000);
    await page.screenshot({
      path: testInfo.outputPath(`pollfy-refined-${width}-create-pt.png`),
      fullPage: true,
    });
    await language(page, "English");
    await expect(page.locator("html")).toHaveAttribute("lang", "en");
    await expect(page.locator("#question")).toHaveValue(
      "Reunião de São Paulo: ação e integração?",
    );
    await expect(page.locator("#option-1")).toHaveValue("23:00");
    await expect(page.locator("#end-date-1")).toHaveValue("2030-11-30");
    await expect(page.locator("#timezone")).toHaveValue("America/New_York");
    await expect(page.locator(".preview-options")).toContainText(
      "11/29, 23:00–11/30, 02:00",
    );
    await expect(page.locator(".timezone-note")).toHaveText("New York time");
    await page.waitForTimeout(1000);
    await page.screenshot({
      path: testInfo.outputPath(`pollfy-refined-${width}-create-en.png`),
      fullPage: true,
    });
    const creation = page.waitForResponse(
      (r) => r.url().endsWith("/api/polls") && r.request().method() === "POST",
    );
    await page
      .getByRole("button", { name: "Create poll", exact: true })
      .click();
    const result = await creation;
    expect(result.status()).toBe(201);
    const created = await result.json();
    await expect(page.locator("h1")).toHaveText(
      "Reunião de São Paulo: ação e integração?",
    );
    await expect(page.getByText("No votes yet")).toBeVisible();
    await expect(page.locator(".result-track")).toHaveCount(0);
    await expect(
      page.getByRole("heading", { name: "Poll link", exact: true }),
    ).toBeVisible();
    await expect(
      page.getByRole("heading", {
        name: "Private administration link",
        exact: true,
      }),
    ).toBeVisible();
    await page.waitForTimeout(1000);
    await page.screenshot({
      path: testInfo.outputPath(`pollfy-refined-${width}-admin-en.png`),
      fullPage: true,
    });
    const stored = await (
      await page.request.get(`/api/polls/${created.id}`)
    ).json();
    expect(stored.timezone).toBe("America/New_York");
    expect(new Date(stored.options[0].starts_at).toISOString()).toBe(
      "2030-11-29T20:00:00.000Z",
    );
    expect(stored.options[0].ends_at).toBeUndefined();
    expect(new Date(stored.options[1].ends_at).toISOString()).toBe(
      "2030-11-30T07:00:00.000Z",
    );
    await language(page, "Português");
    await expect(page.getByText("Nenhum voto ainda")).toBeVisible();
    await expect(
      page.getByRole("heading", { name: "Link da enquete", exact: true }),
    ).toBeVisible();
    await page.waitForTimeout(1000);
    await page.screenshot({
      path: testInfo.outputPath(`pollfy-refined-${width}-admin-pt.png`),
      fullPage: true,
    });
    await page.getByRole("link", { name: "Ver enquete", exact: true }).click();
    await expect(page.locator(".choice-label").first()).toHaveText(
      "29/11, 15h",
    );
    await expect(page.locator(".choice-letter")).toHaveCount(0);
    await page.waitForTimeout(1000);
    await page.screenshot({
      path: testInfo.outputPath(`pollfy-refined-${width}-vote-pt.png`),
      fullPage: true,
    });
    await page.getByRole("radio").nth(1).check();
    await language(page, "English");
    await expect(page.getByRole("radio").nth(1)).toBeChecked();
    await page.waitForTimeout(1000);
    await page.screenshot({
      path: testInfo.outputPath(`pollfy-refined-${width}-vote-en.png`),
      fullPage: true,
    });
    await page.getByRole("button", { name: "Vote", exact: true }).click();
    await expect(
      page.getByRole("button", { name: "Vote recorded", exact: true }),
    ).toBeVisible();
    await page
      .getByRole("button", { name: "View results", exact: true })
      .click();
    await expect(page.locator(".count-label")).toHaveText("1 vote");
    await expect(page.locator(".result-top").nth(1)).toContainText("100%");
    await language(page, "Português");
    await expect(page.locator(".count-label")).toHaveText("1 voto");
    await page.goto(`/p/${created.id}/admin`);
    await expect(page.locator(".count-label")).toHaveText("1 voto");
    await expect(page.locator(".result-top").nth(1)).toContainText(
      "29/11, 23h–30/11, 2h",
    );
    await language(page, "English");
    await page.reload();
    await expect(page.locator("html")).toHaveAttribute("lang", "en");
    await page
      .getByRole("button", { name: "Close voting", exact: true })
      .click();
    await expect(page.getByRole("dialog")).toContainText("Close this poll?");
    await page.getByRole("button", { name: "Keep voting open" }).click();
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBe(true);
    expect(errors).toEqual([]);
    await context.close();
  });
}

test("legacy timezone, localized errors and daylight saving validation", async ({
  page,
  request,
}) => {
  const response = await request.post("/api/polls", {
    data: {
      question: "Quando?",
      type: "schedule",
      options: [
        { starts_at: "2030-11-29T18:00:00Z" },
        { starts_at: "2030-11-30T02:00:00Z", ends_at: "2030-11-30T05:00:00Z" },
      ],
    },
  });
  expect(response.status()).toBe(201);
  const { id } = await response.json();
  await page.route(`**/api/polls/${id}`, async (route) => {
    const upstream = await route.fetch();
    const old = await upstream.json();
    delete old.timezone;
    await route.fulfill({ response: upstream, json: old });
  });
  await page.goto(`/p/${id}`);
  await expect(page.locator(".choice-label").first()).toHaveText("29/11, 15h");
  await expect(page.locator(".timezone-note")).toHaveText(
    "Horário de São Paulo",
  );
  await page.getByRole("button", { name: "Votar", exact: true }).click();
  await expect(page.getByRole("alert")).toContainText("Escolha uma opção");
  await language(page, "English");
  await expect(page.getByRole("alert")).toContainText("Choose an option");
  await page.goto("/create");
  await page.getByLabel("What is the question?").fill("DST");
  await page.getByRole("button", { name: "Times", exact: true }).click();
  await page.locator(".settings summary").click();
  await page.locator("#timezone").selectOption("America/New_York");
  await page.locator("#date-0").fill("2030-03-10");
  await page.locator("#option-0").fill("02:30");
  await page.locator("#date-1").fill("2030-11-03");
  await page.locator("#option-1").fill("01:30");
  await page.getByRole("button", { name: "Create poll", exact: true }).click();
  await expect(page.locator("#option-error-0")).toContainText(
    "Nonexistent or ambiguous",
  );
  await expect(page.locator("#option-error-1")).toContainText(
    "Nonexistent or ambiguous",
  );
  await language(page, "Português");
  await expect(page.locator("#option-error-0")).toContainText(
    "inexistentes ou ambíguos",
  );
});

test("English named voting keeps user-written text and names unchanged", async ({
  page,
  request,
}) => {
  const response = await request.post("/api/polls", {
    data: {
      question: "Qual opção?",
      type: "text",
      anonymous: false,
      options: [{ text: "Resultados" }, { text: "Criar enquete" }],
    },
  });
  const { id } = await response.json();
  await page.goto(`/p/${id}`);
  await language(page, "English");
  await expect(page.locator("h1")).toHaveText("Qual opção?");
  await expect(page.locator(".choice-label")).toHaveText([
    "Resultados",
    "Criar enquete",
  ]);
  await expect(page.getByText("Your name appears in the results.")).toHaveCount(
    1,
  );
  await page.getByRole("radio").first().check();
  await page.getByLabel("Your name", { exact: true }).fill("São João");
  await page.getByRole("button", { name: "Vote", exact: true }).click();
  await page.getByRole("button", { name: "View results", exact: true }).click();
  await page.locator(".result-bottom summary").click();
  await expect(page.locator(".result-bottom li")).toHaveText("São João");
  await page.getByRole("button", { name: "Your vote", exact: true }).click();
  await page.getByRole("radio").nth(1).check();
  await expect(
    page.getByRole("button", { name: "Save change", exact: true }),
  ).toBeVisible();
  await language(page, "Português");
  await expect(page.getByLabel("Seu nome", { exact: true })).toHaveValue(
    "São João",
  );
});
