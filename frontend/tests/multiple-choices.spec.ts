import { expect, test } from "@playwright/test";

for (const width of [390, 1440]) {
  test(`create, select, restore, edit and close multiple choices at ${width}px`, async ({
    page,
    browser,
  }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto("/create");
    await page
      .getByLabel("Qual é a pergunta?")
      .fill("Quais atividades você prefere?");
    await page
      .getByRole("textbox", { name: "Opção 1", exact: true })
      .fill("Cinema");
    await page
      .getByRole("textbox", { name: "Opção 2", exact: true })
      .fill("Jantar");
    await page.locator(".settings summary").click();
    await page
      .getByRole("switch", { name: /Permitir múltiplas respostas/ })
      .check();
    const createdResponse = page.waitForResponse(
      (r) => r.url().endsWith("/api/polls") && r.request().method() === "POST",
    );
    await page
      .getByRole("button", { name: "Criar enquete", exact: true })
      .click();
    const response = await createdResponse;
    expect(response.status()).toBe(201);
    const { id, admin_token } = await response.json();
    const base = `/api/polls/${id}`;
    const result = async () => {
      const response = await page.request.get(`${base}/results`, {
        headers: { Authorization: `Bearer ${admin_token}` },
      });
      expect(response.ok()).toBe(true);
      return response.json();
    };
    await page.goto(`/p/${id}`);
    await expect(page.getByRole("checkbox")).toHaveCount(2);
    await expect(page.getByRole("radio")).toHaveCount(0);
    expect((await page.request.get(`${base}/results`)).status()).toBe(403);
    // Clicking the whole label, not just the checkbox, selects each option.
    await page.locator(".vote-choice").first().click();
    await page.locator(".vote-choice").nth(1).click();
    for (const box of await page.getByRole("checkbox").all())
      await expect(box).toBeChecked();
    await page.getByRole("button", { name: "Votar", exact: true }).click();
    await expect(
      page.getByRole("button", { name: "Voto registrado", exact: true }),
    ).toBeVisible();
    let data = await result();
    expect(data.total).toBe(1);
    expect(data.options.map((o: { count: number }) => o.count)).toEqual([1, 1]);
    await page.reload();
    for (const box of await page.getByRole("checkbox").all())
      await expect(box).toBeChecked();
    await page.getByRole("button", { name: "Resultados", exact: true }).click();
    await expect(page.locator(".count-label")).toHaveText("1 voto");
    await expect(page.locator(".result-top strong")).toHaveText([
      "100%",
      "100%",
    ]);
    await page.getByRole("button", { name: "Seu voto", exact: true }).click();
    await page.getByRole("checkbox").first().uncheck();
    await page
      .getByRole("button", { name: "Salvar alteração", exact: true })
      .click();
    await expect(
      page.getByRole("button", { name: "Voto registrado", exact: true }),
    ).toBeVisible();
    data = await result();
    expect(data.total).toBe(1);
    expect(data.options.map((o: { count: number }) => o.count)).toEqual([0, 1]);
    await page.reload();
    await expect(page.getByRole("checkbox").first()).not.toBeChecked();
    await expect(page.getByRole("checkbox").nth(1)).toBeChecked();
    await page.goto(`/p/${id}/admin`);
    await expect(page.locator(".count-label")).toHaveText("1 voto");
    await expect(page.locator(".result-top strong")).toHaveText(["0%", "100%"]);
    await page
      .getByRole("button", { name: "Encerrar votação", exact: true })
      .click();
    await page
      .getByRole("dialog")
      .getByRole("button", { name: "Encerrar votação", exact: true })
      .click();
    await expect(page.locator(".poll-status")).toHaveText("Votação encerrada");
    const context = await browser.newContext();
    const publicPage = await context.newPage();
    await publicPage.goto(new URL(`/p/${id}`, page.url()).href);
    await expect(publicPage.locator(".count-label")).toHaveText("1 voto");
    await expect(publicPage.getByRole("checkbox")).toHaveCount(0);
    await context.close();
  });
}

test("named schedule multiple choices and repeated submissions reset the selection", async ({
  page,
  request,
}) => {
  const response = await request.post("/api/polls", {
    data: {
      question: "Quando podemos nos reunir?",
      type: "schedule",
      anonymous: false,
      allow_multiple: true,
      allow_multiple_choices: true,
      options: [
        { starts_at: "2030-01-01T15:00:00-03:00" },
        {
          starts_at: "2030-01-02T23:00:00-03:00",
          ends_at: "2030-01-03T01:00:00-03:00",
        },
      ],
    },
  });
  expect(response.status()).toBe(201);
  const { id } = await response.json();
  await page.goto(`/p/${id}`);
  await page.getByRole("button", { name: /^Idioma:/ }).click();
  await page
    .getByRole("menuitemradio", { name: "English", exact: true })
    .click();
  for (const box of await page.getByRole("checkbox").all()) await box.check();
  await page.getByRole("button", { name: "Vote", exact: true }).click();
  await expect(page.getByRole("alert")).toBeVisible();
  await page.getByLabel("Your name", { exact: true }).fill("João");
  await page.getByRole("button", { name: "Vote", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "Vote recorded", exact: true }),
  ).toBeVisible();
  await page
    .getByRole("button", { name: "Send another response", exact: true })
    .click();
  for (const box of await page.getByRole("checkbox").all())
    await expect(box).not.toBeChecked();
  await page.getByRole("checkbox").first().check();
  await page.getByRole("button", { name: "Vote", exact: true }).click();
  await expect(
    page.getByRole("button", { name: "Vote recorded", exact: true }),
  ).toBeVisible();
  const data = await (
    await page.request.get(`/api/polls/${id}/results`)
  ).json();
  expect(data.total).toBe(2);
  expect(data.options.map((o: { count: number }) => o.count)).toEqual([2, 1]);
  expect(data.options.map((o: { names: string[] }) => o.names)).toEqual([
    ["João", "João"],
    ["João"],
  ]);
  await page.getByRole("button", { name: "View results", exact: true }).click();
  await expect(page.locator(".count-label")).toHaveText("2 votes");
  await expect(page.locator(".result-top strong")).toHaveText(["100%", "50%"]);
});
