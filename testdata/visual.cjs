const assert = require('node:assert/strict');

// Check the solid colors that the browser actually paints. Ignore hidden
// panels, SVG decoration, and the inactive content of collapsed details.
async function textContrast(page, view) {
  const result = await page.evaluate(() => {
    const rgb = color => color.match(/[\d.]+/g).map(Number);
    const luminance = color => {
      const [r, g, b] = rgb(color).slice(0, 3).map(v => {
        const c = v / 255;
        return c <= .04045 ? c / 12.92 : ((c + .055) / 1.055) ** 2.4;
      });
      return .2126 * r + .7152 * g + .0722 * b;
    };
    const output = { count: 0, min: 100, failures: [] };
    const dialog = document.querySelector('dialog[open]');
    for (const el of (dialog || document.body).querySelectorAll('*')) {
      if (!(el instanceof HTMLElement) || !el.checkVisibility({checkOpacity:true,checkVisibilityCSS:true})) continue;
      if (el.closest('details:not([open])') && !el.closest('summary')) continue;
      const isInput = el.tagName === 'INPUT';
      if (!isInput && ![...el.childNodes].some(n => n.nodeType === 3 && n.nodeValue.trim())) continue;
      const style = getComputedStyle(el);
      const size = parseFloat(style.fontSize);
      if (size === 0) continue;
      const fg = isInput && !el.value ? getComputedStyle(el,'::placeholder').color : style.color;
      let ancestor = el;
      while (ancestor && rgb(getComputedStyle(ancestor).backgroundColor)[3] === 0) ancestor = ancestor.parentElement;
      const bg = getComputedStyle(ancestor).backgroundColor;
      const [lo, hi] = [luminance(fg), luminance(bg)].sort((a,b) => a-b);
      const ratio = (hi + .05) / (lo + .05);
      const minimum = size >= 24 || (size >= 18.67 && Number(style.fontWeight) >= 700) ? 3 : 4.5;
      if (ratio < minimum) output.failures.push({ text: el.innerText.slice(0,42), fg, bg, ratio });
      output.count++;
      output.min = Math.min(output.min, ratio);
    }
    return output;
  });
  assert.ok(result.count > 3, view);
  assert.deepEqual(result.failures, [], view + ' contrast ' + JSON.stringify(result.failures));
  return result;
}

async function focusRing(page, selector) {
  const ok = await page.locator(selector).evaluate(el => {
    const style = getComputedStyle(el);
    if (!el.matches(':focus-visible')) return false;
    if (el.id === 'url') return getComputedStyle(el.closest('.entry')).boxShadow.includes('2px');
    return style.outlineStyle === 'solid' && parseFloat(style.outlineWidth) >= 2;
  });
  assert.ok(ok, 'Visible keyboard focus on ' + selector);
}

async function verifyTheme(page, base) {
  await page.setViewportSize({width:1440,height:960});
  const expectTheme = async theme => {
    await page.locator('html[data-theme="'+theme+'"]').waitFor();
    assert.equal(await page.getByRole('switch', {name:'Dark theme'}).getAttribute('aria-checked'), String(theme === 'dark'));
  };
  await page.emulateMedia({ colorScheme:'dark' });
  await page.goto(base);
  await expectTheme('dark');
  await page.emulateMedia({ colorScheme:'light' });
  await expectTheme('light');
  for (const selector of ['.brand','#help','nav a','#theme']) {
    await page.keyboard.press('Tab');
    await focusRing(page, selector);
  }
  await page.keyboard.press('Space');
  await expectTheme('dark');
  await page.reload();
  await expectTheme('dark');
  await page.locator('#theme').focus();
  await page.keyboard.press('Enter');
  await expectTheme('light');
  await page.emulateMedia({ colorScheme:'dark' });
  await page.reload();
  await expectTheme('light');
  await page.locator('#help').click();
  await page.locator('#automatic').click();
  await expectTheme('dark');
  await page.keyboard.press('Escape');
  assert.equal(await page.evaluate(() => localStorage.length), 0);
  console.log('PASS: keyboard focus, Space/Enter, system changes, both saved preferences, reset to system');
}

module.exports = { textContrast, verifyTheme, focusRing };
