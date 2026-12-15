const { chromium } = require('playwright');
const assert = require('node:assert/strict');
const fs = require('node:fs/promises');
const path = require('node:path');
const crypto = require('node:crypto');
const {textContrast, verifyTheme, focusRing} = require('./visual.cjs');

(async () => {
  const base = process.argv[2];
  const browser = await chromium.launch({ headless: true, channel: 'chrome', chromiumSandbox: true });
  try {
    console.log('Chromium', browser.version());
    const page = await browser.newPage({ acceptDownloads: true });
    const errors = [];
    page.on('pageerror', e => errors.push(e.message));
    page.on('console', msg => {
      if (msg.type() === 'error' && !msg.text().includes('400 (Bad Request)')) errors.push(msg.text());
    });
    page.on('dialog', d => { errors.push(d.message()); d.dismiss(); });
    page.on('request', req => {
      if (!req.url().startsWith(base + '/') && !req.url().startsWith('blob:')) errors.push(req.url());
    });
    page.setDefaultTimeout(5000);
    let theme, minContrast, samples;
    async function snapshot(view, fullPage = true) {
      await page.evaluate(() => document.fonts.ready);
      const dimensions = await page.evaluate(() => [document.documentElement.scrollWidth, innerWidth]);
      assert.equal(dimensions[0], dimensions[1], 'Horizontal overflow on ' + view);
      const stats = await textContrast(page, view);
      minContrast = Math.min(minContrast, stats.min);
      samples += stats.count;
      if (process.env.BVD_SHOTS) {
        await page.screenshot({path: path.join(process.env.BVD_SHOTS, theme+'-'+view+'.png'), fullPage, animations:'disabled'});
      }
    }
    const click = name => page.getByRole('button', {name, exact:true}).click();
    async function readDownload(name, preview, width) {
      const proposed = page.waitForEvent('download');
      await page.getByRole('link',{name:'Download ' + name}).click();
      const download = await proposed;
      assert.equal(download.suggestedFilename(),name);
      const disk = await fs.readFile(await download.path());
      assert.deepEqual(disk,Buffer.from(preview,'utf8'));
      console.log(width, name, disk.length, 'bytes on disk, identical to preview, SHA256',crypto.createHash('sha256').update(disk).digest('hex'));
    }
    async function provenance(demo) {
      assert.equal(await page.evaluate(() => report.demo),demo);
      assert.equal(await page.locator('#mode').textContent(),demo ? 'Demo fixture' : 'Website report');
      assert.ok(await page.locator('#demoNotice').isVisible());
      const notice = await page.locator('#demoNotice').textContent();
      assert.match(notice,demo ? /fictional.*simulated/ : /bounded read-only scan/);
      assert.equal(await page.evaluate(() => document.body.textContent.includes('All responses are simulated')),demo);
      assert.equal(await page.locator('#list').textContent().then(s => s.includes('Linden Cycle')),demo);
    }
    async function demoDownloads(width) {
      for (const name of ['llms.txt','business-context.md']) {
        await click(name);
        const preview = await page.locator('#preview').textContent();
        assert.match(preview,/DEMO FIXTURE — Fictional example/);
        assert.match(preview,/Linden Cycle Works/);
        assert.doesNotMatch(preview,/Fern Studio|Bestel online|Árvíztűrő/);
        await readDownload(name,preview,width);
      }
    }
    await verifyTheme(page, base);
    for (theme of ['light','dark']) {
      await page.emulateMedia({ colorScheme:theme });
      minContrast = 100;
      samples = 0;
      for (const [width, height] of [[1440,960],[390,844],[320,760]]) {
        await page.setViewportSize({width,height});
        const response = await page.goto(base);
        assert.equal(response.status(),200);
        assert.match(response.headers()['content-security-policy'], /default-src 'none'/);
        assert.equal(await page.evaluate(() => [...document.images].every(i => i.complete && i.naturalWidth)),true);
        assert.equal(await page.locator('html').getAttribute('data-theme'), theme);
        await page.evaluate(() => document.fonts.ready);
        assert.deepEqual(await page.evaluate(() => [...document.fonts].map(f => f.status)),['loaded','loaded']);
        assert.equal(await page.locator('#demoNotice').textContent(),'');
        await snapshot('home-' + width);
        await click('How it works');
        assert.ok(await page.getByRole('dialog').isVisible());
        await snapshot('help-'+width,false);
        await click('Close');
        await click('Try a demo');
        await page.locator('#demoNotice').waitFor();
        await provenance(true);
        assert.match(await page.locator('#demoNotice').innerText(),/fictional/);
        assert.match(await page.locator('#preview').textContent(),/DEMO FIXTURE/);
        await snapshot('demo-' + width);
        assert.match(await page.locator('#nextStep').innerText(),/absence does not mean/);
        await click('Review drafts');
        assert.match(await page.locator('#fileAdvice').innerText(),/No llms.txt found/);
        assert.match(await page.locator('#fileAdvice').innerText(),/optional/);
        assert.equal(await page.locator('#existingLink a').count(),0);
        await demoDownloads(width);
        await snapshot('absent-'+width);
        await click('New check');
        assert.equal(await page.locator('#demoNotice').textContent(),'');
        assert.ok(await page.locator('#demoNotice').isHidden());
        const input = page.getByLabel('Public website URL');
        await page.locator('#theme').focus();
        await page.keyboard.press('Tab');
        await focusRing(page, '#url');
        await page.keyboard.press('Tab');
        await focusRing(page, '#submit');
        await snapshot('focus-'+width,false);
        await input.fill('http://127.0.0.1/');
        await click('Check website');
        await page.locator('#error').waitFor();
        assert.match(await page.locator('#error').innerText(),/private/);
        await snapshot('error-'+width,false);
        await input.fill('http://studio.example/work');
        // Hold only the test page's request so a loading capture is reliable.
        // The unmodified form request then continues through the normal handler.
        let release;
        const hold = new Promise(resolve => { release = resolve; });
        await page.route('**/api/scan', async route => { await hold; await route.continue(); }, {times:1});
        await page.keyboard.press('Enter');
        await page.locator('#progress').waitFor();
        await snapshot('loading-'+width,false);
        release();
        await page.getByRole('heading', {name:'studio.example',exact:true}).waitFor();
        await provenance(false);
        const evidence = await page.locator('#list').innerText();
        assert.match(evidence, /Fetched page meta description · “Handmade tableware & pottery classes\.”/);
        assert.doesNotMatch(await page.locator('#attention').innerText(),/No JSON-LD/);
        assert.match(await page.locator('#attention').innerText(),/crawler rules need/);
        assert.match(await page.locator('#nextStep').innerText(),/Check for an existing/);
        assert.ok(await page.locator('#list .source a').count() >= 5);
        const safe = await page.evaluate(() => {
          const urls = ['javascript:alert(1)','file:///unsafe','data:text/html,test','http://name:pw@studio.example/',
            'http://studio.example:8080/','http://other.example/','//studio.example/','bad url'];
          return urls.every(url => evidenceURL(url).tagName === 'SPAN') &&
            [...document.querySelectorAll('#list .source a')].every(a => a.origin === 'http://studio.example' &&
              a.target === '_blank' && a.rel === 'noopener noreferrer' && a.referrerPolicy === 'no-referrer');
        });
        assert.ok(safe, 'unsafe URL rendered as an active link');
        await page.locator('[data-panel="install"]').focus();
        await page.keyboard.press('Tab');
        await focusRing(page,'.finding:first-child .source a');
        for (const term of ['HTTP 200','2 JSON-LD blocks, 1 malformed','Service','/pages.xml','Missing','Unreachable','HTTP 503']) assert.ok(evidence.includes(term),term);
        await page.getByText('Agent rules & sources').click();
        assert.match(await page.locator('#list').innerText(),/GPTBot group · Disallow \/work/);
        await snapshot('report-' + width);
        await page.locator('#theme').click();
        await page.locator('#theme').click();
        assert.equal(await page.locator('html').getAttribute('data-theme'),theme);
        assert.equal(await page.locator('details[open]').count(),1);
        await click('Review drafts');
        assert.match(await page.locator('#fileAdvice').innerText(),/comparison unavailable/);
        assert.match(await page.locator('#merge').innerText(),/compare it manually/);
        assert.equal(await page.locator('#existingLink a').count(),0);
        for (const name of ['llms.txt','business-context.md']) {
          await click(name);
          if (name==='llms.txt') await snapshot('llms-'+width);
          else {
            await page.keyboard.press('Tab');
            await focusRing(page, '#download');
          }
          const preview = await page.locator('#preview').innerText();
          assert.match(preview,/Owner review required/);
          assert.match(preview,/http:\/\/studio\.example\/schedule/);
          assert.match(preview,/Fern Studio/);
          assert.match(preview,/Pottery classes/);
          assert.match(preview,/Handmade tableware & pottery classes\./);
          assert.match(preview,/Source page meta description: “Handmade tableware & pottery classes\.”/);
          assert.match(preview,/Pistolets & stokbrood · Árvíztűrő tükörfúrógép/);
          assert.doesNotMatch(preview,/Pistolets &amp;|tableware &amp;/);
          assert.match(preview,/&lt;img src=x onerror=alert\(1\)&gt;/);
          assert.doesNotMatch(preview,/Replace all placeholders/);
          if (name==='business-context.md') assert.match(preview,/Unknown details/);
          assert.doesNotMatch(preview,/Linden Cycle|DEMO FIXTURE/);
          assert.equal(await page.locator('#preview *').count(),0);
          await readDownload(name,preview,width);
        }
        await snapshot('drafts-' + width);
        await click('Installation guide');
        assert.equal(await page.locator('#contextPath').innerText(),'http://studio.example/business-context.md');
        await snapshot('install-' + width);
        await click('Back to drafts');
        await click('New check');
        await input.fill('http://studio.example/nl');
        await click('Check website');
        await page.locator('#findings').waitFor();
        await provenance(false);
        assert.match(await page.locator('#attention').innerText(),/No JSON-LD found in the fetched HTML\./);
        const dutch = await page.locator('#list').innerText();
        for (const word of ['No meta description','SEO settings','schema settings','verified business facts','developer','microdata','RDFa','JavaScript']) {
          assert.ok(dutch.includes(word),word);
        }
        await snapshot('nl-findings-' + width);
        await click('Review drafts');
        for (const name of ['llms.txt','business-context.md']) {
          await click(name);
          const preview = await page.locator('#preview').innerText();
          assert.match(preview,/next step: \[Bestel online\]\(<http:\/\/studio\.example\/webshop>\)/i);
          assert.match(preview,/destination not checked, checkout not tested/);
          assert.doesNotMatch(preview,/Offering: “|Zoeken|Aanmelden|Geen producten|Favoriete producten/);
          assert.ok(preview.includes(name==='llms.txt'?'Offering unknown':'Offering: [Owner'));
          await readDownload(name,preview,width);
        }
        await snapshot('nl-drafts-' + width);
        await click('Installation guide');
        await click('Back to drafts');
        await page.locator('[data-panel="findings"]').click();
        assert.ok(await page.locator('#findings').isVisible());
        // A demo after two normal reports must replace evidence and both files.
        // The input still contains the normal scan URL when demo is selected.
        await click('New check');
        assert.equal(await input.inputValue(),'http://studio.example/nl');
        await click('Try a demo');
        await page.getByRole('heading',{name:'linden-cycles.example',exact:true}).waitFor();
        await provenance(true);
        const demoEvidence = await page.locator('#list').textContent();
        assert.doesNotMatch(demoEvidence,/studio\.example|No meta description|HTTP 503/);
        await click('Review drafts');
        await demoDownloads(width);
        // Isolated display fixture for the existing-file branch. The report
        // files stay unchanged, and the real demo is restored afterward.
        const savedReport = await page.evaluate(() => structuredClone(report));
        const existingText = '# Existing guide\nCafé 🏺\n';
        await page.evaluate(({saved, existingBytes}) => {
          const sample = structuredClone(saved);
          sample.findings.find(f => f.kind === 'llms').state = 'Found';
          sample.comparison = {
            existingBytes, draftBytes: new TextEncoder().encode(sample.files['llms.txt']).length,
            existingLines: 2, draftLines: 10, identical: false
          };
          showReport(sample);
          showPanel('drafts');
        }, {saved: savedReport, existingBytes: Buffer.byteLength(existingText, 'utf8')});
        assert.equal(await page.locator('#comparison').textContent(),
          'The files differ. Website’s existing llms.txt · ' + Buffer.byteLength(existingText, 'utf8') +
          ' UTF-8 bytes, 2 nonempty lines. Generated llms.txt draft · ' +
          Buffer.byteLength(savedReport.files['llms.txt'], 'utf8') + ' UTF-8 bytes, 10 nonempty lines.');
        assert.match(await page.locator('#merge').textContent(), /Back up the current file.*Do not overwrite it with this draft/);
        await page.evaluate(saved => showReport(saved), savedReport);
        await click('New check');
        await input.fill('http://studio.example/app');
        await click('Check website');
        await page.locator('#findings').waitFor();
        await provenance(false);
        assert.match(await page.locator('#outcome').textContent(), /could not confirm/);
        assert.match(await page.locator('#list').textContent(), /does not run JavaScript/);
        assert.doesNotMatch(await page.locator('#findings').textContent(), /No JSON-LD found|No meta description|SEO settings/);
        await click('Review drafts');
        for (const name of ['llms.txt','business-context.md']) {
          await click(name);
          const preview = await page.locator('#preview').textContent();
          assert.match(preview, /\[Owner/);
          assert.doesNotMatch(preview, /Loading|Linden Cycle|DEMO FIXTURE/);
        }
        assert.deepEqual(await page.context().cookies(),[]);
        assert.deepEqual(await page.evaluate(() => Object.keys(localStorage)),['bvd.readiness.theme']);
        await page.locator('#help').click();
        await page.locator('#automatic').click();
        await click('Close');
        assert.deepEqual(errors,[]);
        console.log(width, 'PASS: demo, blocked input, report, both downloads, install, no overflow or external requests');
      }
      for (const width of [420,680,768,1024,1280]) {
        await page.setViewportSize({width,height:820});
        await page.goto(base);
        await snapshot('home-' + width);
      }
      console.log('Additional home widths passed: 420, 680, 768, 1024, 1280');
      const [width,height] = theme === 'light' ? [941,667] : [956,674];
      await page.setViewportSize({width,height});
      await page.goto(base);
      await snapshot('reference', false);
      console.log(theme, samples, 'visible text samples, lowest measured contrast', minContrast.toFixed(2));
      assert.deepEqual(errors,[]);
    }
  } finally { await browser.close(); }
})().catch(err => {console.error(err); process.exitCode = 1;});
