import { test, expect } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';

const ROUTES = [
  '/',
  '/foundations/ethos/',
  '/foundations/anti-patterns/',
  '/dnas/catalog/',
  '/specimens/workbench/',
  '/native/multi-platform/'
];

for (const route of ROUTES) {
  for (const mode of ['light', 'dark'] as const) {
    test(`WCAG 2.1 AA contrast & a11y on ${route} (${mode})`, async ({ page }) => {
      await page.emulateMedia({ colorScheme: mode });
      await page.goto(route, { waitUntil: 'networkidle' });
      await page.evaluate((m) => {
        document.documentElement.dataset.theme = m;
        const wb = document.getElementById('dk-workbench');
        if (wb) wb.dataset.theme = m;
      }, mode);

      const results = await new AxeBuilder({ page })
        .withTags(['wcag2a', 'wcag2aa', 'wcag21aa'])
        .analyze();

      expect(results.violations, JSON.stringify(results.violations, null, 2)).toEqual([]);
    });
  }
}
