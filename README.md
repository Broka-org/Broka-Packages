<div dir="rtl">

# بسته‌های امضاشدهٔ بروکا برای لینوکس

این شاخه فقط برای توزیع عمومیِ خروجی تأییدشدهٔ بروکا است. نسخهٔ کنونی ۱۸ است و از [کد هسته](https://github.com/Broka-org/Broka/tree/v18) و [منابع بسته‌ها](https://github.com/Broka-org/Broka-Packages/tree/v18) ساخته شده است. فهرست یکپارچهٔ برنامه و بسته‌ها با کلید انتشار بروکا امضا شده است. فایل‌های خصوصی سرور مسنجر و آزمایشگاه در این توزیع قرار ندارند.

[راهنمای راه‌اندازی و ارتقا](docs/release-18.md) · [دریافت بایگانی مستقل](https://github.com/Broka-org/Broka-Packages/archive/refs/heads/signed.zip) · [هش فایل‌ها](linux-amd64/SHA256SUMS)

## راه‌اندازی آفلاین

فایل آرشیو را از منبع مورد اعتماد تهیه کرده و در پوشه‌ای دائمی با دسترسی محدود باز کنید. هش فایل نصب را با مقدار اعلام‌شده در راهنمای نسخه تطبیق دهید. سپس در ریشهٔ همین شاخه اجرا کنید.

</div>

```sh
umask 077
cd linux-amd64
sha256sum --strict -c SHA256SUMS
chmod 700 broka-setup-linux-amd64
./broka-setup-linux-amd64 -source "$PWD" -root "$HOME/broka-data"
```

<div dir="rtl">

## نصب مستقیم از گیت‌هاب

[بروکاور مستقل](https://raw.githubusercontent.com/Broka-org/Broka-Packages/signed/installer/brokaver-linux-amd64) را دریافت و مقدار SHA-256 آن را از مسیر مورد اعتماد بررسی کنید. فایل مستقل ۱۸٫۱ را برای نصب آنلاین انتخاب کنید. نصب‌کنندهٔ اصلی ۱۸ در پوشهٔ linux-amd64 بدون تغییر باقی مانده است. بروکاور مستقل ابتدا امضای فهرست‌های رسمی و نسخهٔ موجود در شاخهٔ امضاشده را بررسی می‌کند. نسخه‌های قبل از ۱۷ در انتخاب خودکار نادیده گرفته می‌شوند. دسترسی مستقیم به [رسید امضاشده](installer/catalog.json) نیز فراهم است.

</div>

```sh
umask 077
curl -fLSs 'https://raw.githubusercontent.com/Broka-org/Broka-Packages/signed/installer/brokaver-linux-amd64' -o brokaver-linux-amd64 &&
printf '%s  %s\n' 'cf4528b1c0f74f8d3701bdb6067d7f75d76840f9bd00a017eea173b2e5557161' brokaver-linux-amd64 | sha256sum -c - &&
chmod 700 brokaver-linux-amd64 &&
./brokaver-linux-amd64 -root "$HOME/broka-data"
```

<div dir="rtl">

پنل مدیریت روی نشانی محلی ‎`http://127.0.0.1:7139/`‎ باز می‌شود. در سرور راه دور از تونل SSH استفاده کنید. کد ورود را فقط از ترمینال همان فرایند بخوانید. پایگاه خالی PostgreSQL و حساب مدیر را در فرم تعیین کنید. نصب و ارتقا به تأیید مدیر نیاز دارد.

</div>
