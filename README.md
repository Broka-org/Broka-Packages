<div dir="rtl">

# بسته‌های بروکا

این مخزن شامل ۳۵ افزونه و هشت قالب مستقل برای [بروکا](https://github.com/Broka-org/Broka) است. سرویس‌ها این پوشه‌ها را در فایل اجرایی جاسازی نمی‌کنند. هر پوشه یک محصول قابل نسخه‌بندی با پروندهٔ `package.json` است.

این مخزن انتشار، نسخهٔ مشخصی از [منبع افزونه‌ها](https://github.com/Broka-org/Broka-Plugins) و [منبع قالب‌ها](https://github.com/Broka-org/Broka-Styles) را با Git submodule انتخاب می‌کند. برای دریافت کامل از دستور زیر استفاده کنید.

```sh
git clone --recurse-submodules https://github.com/Broka-org/Broka-Packages.git broka-packages
```

برای ارتقای checkout قدیمی، تغییرات محلی را نگه دارید، شاخهٔ اصلی را به‌روز کنید و سپس دستور زیر را اجرا کنید.

```sh
git submodule update --init --recursive
```

## نصب از گیت‌هاب

در پیشخوان فروم به `/admin?section=extensions` و در بلاگ یا مسنجر مستقل به `/extensions` بروید. «دریافت فهرست» را انتخاب کنید. تنها بسته‌های سازگار با همان سرویس نمایش داده می‌شوند. پس از نصب قالب می‌توان پیش‌فرض سایت و انتخاب شخصی را جداگانه تنظیم کرد. حذف بسته، محتوای کاربر را پاک نمی‌کند. اگر بسته‌ای به آن وابسته باشد ابتدا باید وابسته را حذف کنید.

برای نصب دستی روی سرور، مقدار `BROKA_CATALOG` را به [کانال رسمی](https://github.com/Broka-org/Broka/releases/latest) یا مسیر انتشار محلی خود متصل کنید. دستور دقیق در [راهنمای انتشار](https://github.com/Broka-org/Broka/blob/main/docs/distribution.md) آمده است. فایل‌های این مخزن برای بازبینی و ساخت‌اند. سرویس امضای کاتالوگ و هش بسته‌ها را کنترل می‌کند.

| سرویس | بسته‌ها |
| --- | --- |
| فروم، بلاگ و مسنجر | `modern`، `classic`، `lagoon`، `paper`، `player` |
| فروم و بلاگ | `bridge`، `related`، `syndication`، `notebook`، `bulletin`، `editorial-policy` |
| بلاگ | `comments` |
| فروم | `activity`، `api`، `bookmarks`، `discovery`، `gallery`، `integrations`، `lab`، `memberships`، `messenger`، `polls`، `push`، `reactions`، `resources`، `search`، `sponsor`، `telegram` |

`telegram` به `api` و `sponsor` به `discovery` وابسته‌اند. اتصال مسنجر در فروم اختیاری است. برنامهٔ مستقل مسنجر همچنان پیام‌ها را به صورت بومی مدیریت می‌کند.

</div>

## Contributing

Check out [Broka](https://github.com/Broka-org/Broka) in a sibling directory. With Go 1.26 and Node.js installed, run the offline validator from this repository.

```sh
(cd ../broka && go run ./cmd/broka-sign -mode check -packages ../broka-packages)
for script in plugins/*/*.js styles/*/*.js; do node --check "$script" || exit 1; done
```

* Place each plugin in `plugins/<id>` and each theme in `styles/<id>`. Use a lowercase ID, a positive integer `Revision`, bilingual names, supported `Targets`, required IDs and an explicit file list. Increment the revision for each changed bundle.
* Each theme includes its own `style.css`, fonts, notices and optional `blog.css` and `theme.js`. Vazirmatn is distributed under the [SIL Open Font License](styles/modern/vazirmatn-license.txt).
* A plugin may supply product-specific views, `shared.html`, `plugin.js`, `plugin.css` and bounded rules. Template definitions must match a vacant `ext-<id>-…` slot in the host. In version 13 a signed `server.lua` can implement a standalone page, form actions, JSON subpaths, a public widget and publishing hooks. See the [runtime reference](https://github.com/Broka-org/Broka/blob/main/docs/runtime.md), [personal notebook](plugins/notebook/server.lua), [notice board](plugins/bulletin/server.lua) and [editorial policy](plugins/editorial-policy/server.lua). New native privileges and SQL contracts require a reviewed host release.
* Document permissions, network behavior, data retention and removal. Include no credentials, personal records or release signing material. Publishers should build only reviewed commits. Signed browser scripts have same-origin privileges.
* The [release guide](https://github.com/Broka-org/Broka/blob/main/docs/distribution.md) covers offline signing. The service and package repositories can be maintained separately.


## Native server code

The SDK revision is pinned by CI. Use `python3 backend/build.py --sdk ../broka --out bin` before signing. Native packages share a product-specific engine and run with product permissions. Review all source and publish only verified builds. Update the gitlinks here after reviewing the individual component commits. Use a new catalog version for every engine release. See the [security and deployment model](https://github.com/Broka-org/Broka/blob/main/docs/architecture.md).

## Optional play and calendar bundles

Install smile-gold, smile-social or smile-pixel for hand-drawn previews with Unicode output. The games arcade-four, arcade-pairs and arcade-orbit use the same play-tools toolbar. Share a Four in a Row move by inserting its B4 code into a draft. Only the user sends the message.

Install composer-scenes, snowfall or blossoms. They depend on season-studio. Open /x/season-studio as administrator to configure the calendar, override dates, motion, weather and idle delay. Visitors can pause effects for their browser. [Operator guide](https://github.com/Broka-org/Broka/blob/main/docs/release-15.md).
