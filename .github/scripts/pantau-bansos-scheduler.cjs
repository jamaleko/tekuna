const { chromium } = require('playwright');

(async () => {
  const browser = await chromium.launch({ headless: true });
  const page = await browser.newPage();
  page.setDefaultTimeout(45000);

  try {
    console.log('Login ke WordPress...');
    await page.goto('https://lkazex.web.id/wp-login.php', { waitUntil: 'domcontentloaded' });
    await page.locator('#user_login').fill(process.env.WP_USERNAME);
    await page.locator('#user_pass').fill(process.env.WP_PASSWORD);
    await page.locator('#wp-submit').click();
    await page.waitForLoadState('domcontentloaded');

    console.log('Membuka halaman Pantau Bansos...');
    await page.goto('https://lkazex.web.id/wp-admin/admin.php?page=lkazex-pantau-bansos', { waitUntil: 'domcontentloaded' });
    const button = page.locator('#lkazex-pantau-start');
    await button.waitFor({ state: 'visible' });

    if (await button.isDisabled()) {
      console.log('Tidak ada keyword Pantau Bansos yang belum diterbitkan.');
      await browser.close();
      return;
    }

    await button.click();
    const status = page.locator('#lkazex-pantau-status');
    await status.waitFor({ state: 'visible' });

    const deadline = Date.now() + 27 * 60 * 1000;
    while (Date.now() < deadline) {
      const message = (await status.innerText()).trim();
      console.log(message);
      if (message.includes('Berhasil diterbitkan')) {
        await browser.close();
        return;
      }
      if (/Workflow gagal|Gagal|Waktu tunggu habis|tidak memiliki izin|Tidak ada keyword/i.test(message)) {
        throw new Error(message);
      }
      await page.waitForTimeout(15000);
    }
    throw new Error('Batas waktu menunggu penerbitan Pantau Bansos terlampaui.');
  } catch (error) {
    console.error(error);
    await page.screenshot({ path: 'pantau-bansos-error.png', fullPage: true }).catch(() => {});
    process.exitCode = 1;
  } finally {
    await browser.close();
  }
})();
