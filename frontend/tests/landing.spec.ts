import { test, expect } from "@playwright/test";
for (const width of [390, 1440]) {
  test(`landing: navigation, languages, themes and accessibility at ${width}px`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 900 });
    const errors: string[] = [];
    page.on("pageerror", (e) => errors.push(e.message));
    const apiCalls: string[] = [];
    page.on("request", (r) => {
      if (r.url().includes("/api/polls")) apiCalls.push(r.url());
    });
    await page.goto("/");
    await expect(page.locator("h1")).toContainText("Uma pergunta.");
    const cta = page.getByRole("link", { name: "Criar Enquete", exact: true });
    await expect(cta).toHaveAttribute("href", "/create");
    const box = await cta.boundingBox();
    expect(box!.y).toBeGreaterThanOrEqual(0);
    expect(box!.y + box!.height).toBeLessThanOrEqual(900);
    await expect(page.locator(".demo-meta")).toHaveCount(3);
    await expect(page.locator(".creator-identity img")).toHaveAttribute(
      "src",
      "/images/steven-github.jpg",
    );
    await page.locator(".creator-identity img").scrollIntoViewIfNeeded();
    await expect
      .poll(() =>
        page.locator(".creator-identity img").evaluate((el) => ({
          loaded:
            (el as HTMLImageElement).complete &&
            (el as HTMLImageElement).naturalWidth > 0,
        })),
      )
      .toEqual({ loaded: true });
    await expect(page.locator(".project-card")).toHaveCount(2);
    await expect(page.locator(".project-card").nth(1).locator("a")).toHaveCount(
      0,
    );
    await expect(
      page.getByRole("link", { name: "Ver no GitHub", exact: true }),
    ).toHaveAttribute("href", "https://github.com/steven-dev8/liftwork");
    for (const link of await page
      .getByRole("link", { name: "LinkedIn", exact: true })
      .all())
      await expect(link).toHaveAttribute(
        "href",
        "https://www.linkedin.com/in/carlos-costa-952763328",
      );
    await page.getByRole("button", { name: "Voltar ao topo" }).click();
    await expect.poll(() => page.evaluate(() => scrollY)).toBe(0);
    await expect(page.locator(".brand")).toBeFocused();
    await page.getByRole("button", { name: "Idioma: Português" }).click();
    await page
      .getByRole("menuitemradio", { name: "English", exact: true })
      .click();
    await expect(page.locator("html")).toHaveAttribute("lang", "en");
    await expect(page.locator("h1")).toContainText("One question.");
    await expect(page.locator(".creator-card")).toContainText(
      "Student · Developer",
    );
    await expect(page.locator(".project-status")).toHaveText("In development");
    await expect(page.locator(".landing-footer")).toContainText(
      "Created by steven-dev",
    );
    await page.getByRole("button", { name: "Enable dark mode" }).click();
    await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
    const landingHeader = await page.locator(".header-inner").boundingBox();
    expect(
      await page
        .locator(".creator-identity")
        .evaluate((el) => getComputedStyle(el).fontFamily),
    ).toContain("Geist Variable");
    await expect(page.locator(".creator-bio")).not.toContainText(
      "On Gorim Web",
    );
    expect(
      await page.evaluate(
        () =>
          getComputedStyle(document.body).backgroundColor ===
          getComputedStyle(document.querySelector(".landing-footer")!)
            .backgroundColor,
      ),
    ).toBe(true);
    await page.getByRole("link", { name: "Create Poll", exact: true }).click();
    const createHeader = await page.locator(".header-inner").boundingBox();
    expect(createHeader?.x).toBe(landingHeader?.x);
    expect(createHeader?.width).toBe(landingHeader?.width);
    expect(createHeader?.height).toBe(landingHeader?.height);
    await expect(page).toHaveURL(/\/create$/);
    await expect(
      page.getByRole("textbox", { name: "What is the question?" }),
    ).toBeVisible();
    await page.getByRole("link", { name: "Pollfy, home", exact: true }).click();
    await expect(page.locator("h1")).toContainText("One question.");
    await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
    await page.reload();
    await expect(page.locator("html")).toHaveAttribute("lang", "en");
    await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
    for (const size of [320, 390, 768, 820, 1024, 1440]) {
      await page.setViewportSize({ width: size, height: 900 });
      expect(
        await page.evaluate(
          () => document.documentElement.scrollWidth <= innerWidth,
        ),
      ).toBe(true);
      const rect = await page
        .getByRole("link", { name: "Create Poll", exact: true })
        .boundingBox();
      expect(rect!.y + rect!.height).toBeLessThanOrEqual(900);
    }
    for (const language of ["Português", "English"]) {
      await page.getByRole("button", { name: /^(Idioma|Language):/ }).click();
      await page
        .getByRole("menuitemradio", { name: language, exact: true })
        .click();
      for (const theme of ["light", "dark"]) {
        if ((await page.locator("html").getAttribute("data-theme")) !== theme) {
          await page
            .getByRole("button", { name: /^(Ativar modo|Enable .* mode)/ })
            .click();
        }
        await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
        await expect(page.locator(".creator-card")).toContainText(
          language === "Português"
            ? "Estudante · Programador"
            : "Student · Developer",
        );
        for (const viewport of [
          { width: 320, height: 568 },
          { width, height: 844 },
        ]) {
          await page.setViewportSize(viewport);
          const rect = await page.locator(".landing-cta").boundingBox();
          expect(rect!.y + rect!.height).toBeLessThanOrEqual(viewport.height);
          expect(
            await page.evaluate(
              () => document.documentElement.scrollWidth <= innerWidth,
            ),
          ).toBe(true);
        }
      }
    }
    await page.locator(".hero-about").focus();
    await page.keyboard.press("Shift+Tab");
    await expect(page.locator(".landing-cta")).toBeFocused();
    expect(
      await page
        .locator(".landing-cta")
        .evaluate((el) => getComputedStyle(el).outlineStyle),
    ).toBe("solid");
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.reload();
    await expect(page.locator("h1")).toBeVisible();
    expect(
      await page
        .locator("h1")
        .evaluate((el) => getComputedStyle(el).animationName),
    ).toBe("none");
    await expect(page.locator(".reveal-pending")).toHaveCount(0);
    expect(errors).toEqual([]);
    expect(apiCalls).toEqual([]);
  });
}

test("footer social links open the supplied profiles by click and keyboard", async ({
  page,
  context,
}) => {
  // Check real link activation without depending on third-party login or availability.
  for (const host of ["github.com", "www.linkedin.com"]) {
    await context.route(`https://${host}/**`, (route) =>
      route.fulfill({
        status: 200,
        contentType: "text/html",
        body: "<title>Profile destination</title>",
      }),
    );
  }
  for (const width of [390, 1440]) {
    await page.setViewportSize({ width, height: 900 });
    await page.goto("/");
    await expect(page.locator(".landing-footer-top p")).toContainText(
      "© Criado por",
    );
    for (const [name, url] of [
      ["GitHub", "https://github.com/steven-dev8"],
      ["LinkedIn", "https://www.linkedin.com/in/carlos-costa-952763328"],
    ]) {
      const link = page
        .locator(".landing-footer-top nav")
        .getByRole("link", { name, exact: true });
      const popupReady = page.waitForEvent("popup");
      if (name === "GitHub") await link.click();
      else {
        await link.focus();
        await page.keyboard.press("Enter");
      }
      const popup = await popupReady;
      await popup.waitForURL(url!);
      await popup.close();
      await expect(page).toHaveURL(/\/$/);
    }
    expect(
      await page
        .locator(".creator-bio")
        .evaluate((el) => getComputedStyle(el).textAlign),
    ).toBe("center");
    expect(
      await page
        .locator(".creator-socials a")
        .first()
        .evaluate((el) => getComputedStyle(el).borderBottomWidth),
    ).toBe("0px");
  }
});
