import { expect, test } from "@playwright/test";

for (const width of [390, 1440]) {
  test(`multiple-choice state, keyboard, validation and retry at ${width}px`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 900 });
    const poll = {
      id: "multi-ui",
      question: "Quais opções?",
      type: "text",
      anonymous: true,
      allow_multiple: false,
      allow_multiple_choices: true,
      status: "open",
      has_voted: false,
      editable: true,
      options: [
        { id: "a", text: "Cinema" },
        { id: "b", text: "Jantar" },
      ],
    };
    await page.route("**/api/polls/multi-ui", (route) =>
      route.fulfill({ json: poll }),
    );
    let payload: unknown;
    await page.route("**/api/polls/multi-ui/votes", (route) => {
      payload = route.request().postDataJSON();
      return route.fulfill({
        status: 503,
        json: { error: { code: "unavailable" } },
      });
    });
    await page.goto("/p/multi-ui");
    await expect(page.getByRole("radio")).toHaveCount(0);
    await page.getByRole("button", { name: "Votar", exact: true }).click();
    await expect(page.getByRole("alert")).toContainText(
      "Escolha pelo menos uma opção",
    );
    await expect(page.getByRole("checkbox").first()).toBeFocused();
    expect(payload).toBeUndefined();
    await page.keyboard.press("Space");
    await page.keyboard.press("Tab");
    await page.keyboard.press("Space");
    for (const box of await page.getByRole("checkbox").all())
      await expect(box).toBeChecked();
    await expect(page.locator(".vote-choice.selected")).toHaveCount(2);
    await page.getByRole("button", { name: /^Idioma:/ }).click();
    await page
      .getByRole("menuitemradio", { name: "English", exact: true })
      .click();
    await expect(
      page.getByText("You can choose more than one option."),
    ).toBeVisible();
    for (const box of await page.getByRole("checkbox").all())
      await expect(box).toBeChecked();
    await page.getByRole("button", { name: "Vote", exact: true }).click();
    await expect(page.getByRole("alert")).toContainText("Could not");
    expect(payload).toEqual({ option_ids: ["a", "b"] });
    for (const box of await page.getByRole("checkbox").all())
      await expect(box).toBeChecked();
    await expect(
      page.getByRole("button", { name: "Vote recorded", exact: true }),
    ).toHaveCount(0);
    await page.getByRole("checkbox").first().uncheck();
    await page.getByRole("checkbox").nth(1).uncheck();
    await page.getByRole("button", { name: "Vote", exact: true }).click();
    await expect(page.getByRole("alert")).toContainText(
      "Choose at least one option",
    );
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBe(true);
  });
}

test("legacy poll without new fields retains single selection and restores previous vote", async ({
  page,
}) => {
  await page.route("**/api/polls/legacy-ui", (route) =>
    route.fulfill({
      json: {
        id: "legacy-ui",
        question: "Escolha",
        type: "text",
        anonymous: true,
        allow_multiple: false,
        status: "open",
        has_voted: true,
        editable: true,
        options: [
          { id: "a", text: "A" },
          { id: "b", text: "B" },
        ],
        previous_vote: { id: 1, option_id: "b" },
      },
    }),
  );
  await page.route("**/api/polls/legacy-ui/results", (route) =>
    route.fulfill({
      json: {
        poll_id: "legacy-ui",
        status: "open",
        total: 1,
        options: [
          { id: "a", text: "A", count: 0 },
          { id: "b", text: "B", count: 1 },
        ],
      },
    }),
  );
  let payload: unknown;
  await page.route("**/api/polls/legacy-ui/votes", (route) => {
    payload = route.request().postDataJSON();
    return route.fulfill({ json: { id: 1, option_id: "a" } });
  });
  await page.goto("/p/legacy-ui");
  await expect(page.getByRole("checkbox")).toHaveCount(0);
  await expect(page.getByRole("radio").nth(1)).toBeChecked();
  await page.getByRole("radio").first().check();
  await expect(page.getByRole("radio").nth(1)).not.toBeChecked();
  await page
    .getByRole("button", { name: "Salvar alteração", exact: true })
    .click();
  await expect(
    page.getByRole("button", { name: "Voto registrado", exact: true }),
  ).toBeVisible();
  expect(payload).toEqual({ option_id: "a" });
});
