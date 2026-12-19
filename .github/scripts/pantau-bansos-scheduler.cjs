
const { chromium } = require('playwright');

(async () => {
  const browser = await chromium.launch({ headless: true });
  const page = await browser.newPage();
  page.setDefaultTimeout(45000);

  try {
    console.log('Login ke WordPress...');

    await page.goto('https://lkazex.web.id/wp-login.php', {
      waitUntil: 'domcontentloaded'
    });

    await page.locator('#user_login').fill(process.env.WP_USERNAME);
    await page.locator('#user_pass').fill(process.env.WP_PASSWORD);
    await page.locator('#wp-submit').click();
    await page.waitForLoadState('domcontentloaded');

    console.log('Membuka halaman Pantau Bansos...');

    await page.goto(
      'https://lkazex.web.id/wp-admin/admin.php?page=lkazex-pantau-bansos',
      { waitUntil: 'domcontentloaded' }
    );

    const button = page.locator('#lkazex-pantau-start');
    await button.waitFor({ state: 'visible' });

    if (await button.isDisabled()) {
      console.log('Tidak ada keyword Pantau Bansos yang belum diterbitkan.');
      return;
    }

    await button.click();

    const status = page.locator('#lkazex-pantau-status');
    await status.waitFor({ state: 'visible' });

    const deadline = Date.now() + 27 * 60 * 1000;
    let published = false;

    while (Date.now() < deadline) {
      const message = (await status.innerText()).trim();
      console.log(message);

      if (message.includes('Berhasil diterbitkan')) {
        published = true;
        break;
      }

      if (
        /Workflow gagal|Gagal|Waktu tunggu habis|tidak memiliki izin|Tidak ada keyword/i.test(message)
      ) {
        throw new Error(message);
      }

      await page.waitForTimeout(15000);
    }

    if (!published) {
      throw new Error(
        'Batas waktu menunggu penerbitan Pantau Bansos terlampaui.'
      );
    }

    // ==========================================
    // ANALISIS YOAST SEO SETELAH ARTIKEL TERBIT
    // ==========================================

    console.log('Artikel berhasil diterbitkan.');
    console.log('Mencari artikel terbaru kategori Pantau Bansos...');

    await page.goto(
      'https://lkazex.web.id/wp-admin/edit.php?post_type=post&cat=6&orderby=date&order=desc',
      { waitUntil: 'domcontentloaded', timeout: 60000 }
    );

    const latestPost = page.locator('#the-list tr').first();
    await latestPost.waitFor({ state: 'visible', timeout: 60000 });

    const editUrl = await latestPost
      .locator('a.row-title')
      .getAttribute('href');

    if (!editUrl) {
      throw new Error('Link edit artikel terbaru tidak ditemukan.');
    }

    console.log('Membuka editor artikel...');

    await page.goto(editUrl, {
      waitUntil: 'domcontentloaded',
      timeout: 60000
    });

    // Tunggu editor Gutenberg
    await page.locator('#editor').waitFor({
      state: 'visible',
      timeout: 60000
    });

    console.log('Menunggu panel Yoast SEO...');

    // Tunggu panel Yoast
    const yoast = page.locator('#yoast-seo-metabox, .yoast').first();

    await yoast.waitFor({
      state: 'visible',
      timeout: 60000
    });

    await yoast.scrollIntoViewIfNeeded();

    // Beri waktu Yoast menganalisis konten
    console.log('Menunggu analisis SEO dan Readability...');
    await page.waitForTimeout(10000);

    // Kembali ke bagian atas editor
    await page.locator('#editor').scrollIntoViewIfNeeded();

    console.log('Menyimpan hasil analisis Yoast...');

    const updateButton = page.locator(
      'button.editor-post-publish-button, button.editor-post-publish-button__button'
    ).first();

    await updateButton.waitFor({
      state: 'visible',
      timeout: 60000
    });

    await updateButton.click();

    // Tunggu pemberitahuan artikel berhasil diperbarui
    await page.getByText(
      /updated|published|berhasil diperbarui|telah diperbarui/i
    ).first().waitFor({
      state: 'visible',
      timeout: 60000
    });

    console.log('Berhasil! Artikel sudah diperbarui.');
    console.log('Analisis Yoast SEO dan Readability sudah dijalankan.');

  } catch (error) {
    console.error('ERROR:', error);

    await page.screenshot({
      path: 'pantau-bansos-error.png',
      fullPage: true
    }).catch(() => {});

    process.exitCode = 1;

  } finally {
    await browser.close();
  }
})();
