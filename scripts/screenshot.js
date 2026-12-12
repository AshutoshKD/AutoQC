// Usage: node scripts/screenshot.js <in.html> <out.png>
// Produces a 2400x1600 PNG (3:2) from a 1200x800 CSS-pixel page at 2x scale.
const { chromium } = require('playwright');
const path = require('path');

(async () => {
  const [input, output] = process.argv.slice(2);
  const browser = await chromium.launch();
  const page = await browser.newPage({ viewport: { width: 1200, height: 800 }, deviceScaleFactor: 2 });
  await page.goto('file://' + path.resolve(input));
  await page.screenshot({ path: output, fullPage: false });
  await browser.close();
})();
