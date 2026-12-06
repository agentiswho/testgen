# TestGen چگونه کار می‌کند؟

[راهنمای کاربر](README.md) · [English](../en/how-it-works.md) · [افزودن زبان](adding-a-language.md)

این سند پیاده‌سازی فعلی Go را توضیح می‌دهد، نه یک سامانه فرضی پلاگین. پروژه با Go 1.27 و کتابخانه استاندارد نوشته شده است. CLI نقطه ترکیب اجزاست (Composition Root) و آداپتورها به‌صورت صریح ثبت می‌شوند، نه با کشف پویا.

## نقشه مخزن

```text
testgen/
├── cmd/testgen/
│   ├── main.go                  # نقطه ورود باینری
│   └── e2e_test.go              # آزمون باینری و اجرای واقعی تست
├── internal/
│   ├── cli/                     # تفسیر CLI و ترکیب اجزا
│   │   ├── cli.go
│   │   └── cli_test.go
│   ├── core/                    # هماهنگی مراحل تولید
│   │   ├── core.go
│   │   └── core_test.go
│   ├── filesystem/              # snapshot و ذخیره فایل
│   │   ├── filesystem.go
│   │   └── filesystem_test.go
│   ├── language/
│   │   ├── language.go          # قرارداد آداپتور
│   │   ├── registry.go          # انتخاب با شناسه و پسوند
│   │   ├── registry_test.go
│   │   └── golang/
│   │       ├── adapter.go       # تولید و اعتبارسنجی سورس Go
│   │       ├── adapter_test.go
│   │       ├── naming.go        # نرمال‌سازی شناسه Go
│   │       └── naming_test.go
│   └── version/version.go       # اطلاعات نسخه
├── docs/{en,fa}/                 # مستندات و Skillهای دوزبانه
├── .github/workflows/           # CI و Release
├── AGENTS.md                    # دستورالعمل ایجنت‌های مخزن
├── CONTRIBUTING.md
├── Makefile
└── go.mod
```

تست‌های واحد کنار اجزا قرار دارند. فایل `docs/SKILL.md` نسخه سازگار با مسیر قدیمی از Skill انگلیسی است که گردش کار انتشار موجود از آن استفاده می‌کند. مسیر قدیمی معماری و افزودن زبان به مستندات دوزبانه ارجاع می‌دهد.

## جریان اجرا و وابستگی‌ها

```mermaid
flowchart TD
    M["cmd/testgen/main.go"] --> C["internal/cli.Run"]
    C --> R["language.Registry (ثبت Go)"]
    C --> E["core.Engine.Generate"]
    E --> R
    E --> F["filesystem.Read"]
    E --> A["Adapter.Generate"]
    A --> G["Go parser / AST / formatter"]
    E --> W{"Dry-run?"}
    W -->|Yes| O["سورس کامل به CLI/stdout"]
    W -->|No| P["filesystem.Write"]
    P --> O2["Created/Added به CLI"]
```

### نقطه ورود و CLI

فایل [main.go](../../cmd/testgen/main.go) تابع `cli.Run(os.Args[1:], os.Stdout, os.Stderr)` را فراخوانی می‌کند و با کد برگشتی آن خارج می‌شود.

فایل [cli.go](../../internal/cli/cli.go) فلگ‌ها و یک مسیر هدف را به `core.Request` تبدیل می‌کند. راهنما، نسخه، اعتبارسنجی آرگومان و قالب خروجی بر عهده همین لایه است. بعد از تفسیر، یک `language.Registry` تازه می‌سازد و `golang.Adapter{}` را صریح ثبت می‌کند. خطای استفاده کد ۲، خطای تولید یا ثبت کد ۱ و موفقیت کد ۰ دارد. Dry-run کل سورس را چاپ می‌کند؛ نوشتن فایل شناسه و مسیر تست را گزارش می‌دهد.

### موتور Core

فایل [core.go](../../internal/core/core.go) ساختار `Request` شامل مسیر، نام، توضیح، زبان، پکیج و dry-run و ساختار `Result` شامل شناسه، سورس و وضعیت ایجاد فایل را تعریف می‌کند. تابع `Engine.Generate` عملیات را هماهنگ می‌کند. شبه‌کد ساده‌شده:

```text
generate(request):
    require nonblank path and name
    adapter = registry.select(path, explicit language)
    adapter.validate_target(path)
    reject package option unless adapter ID is "go"
    old = filesystem.read(path)
    generated = adapter.generate(
        path, name, comment, package option, old.data, old.exists
    )
    if not dry_run:
        filesystem.write(path, generated.source, old)
    return identifier, complete source, created = not old.exists
```

در صورت خطا در هر مرحله، همان خطا بازگردانده می‌شود و بعد از شکست تولید، نوشتن انجام نمی‌شود. Core نام‌گذاری یا ویرایش سورس مخصوص زبان‌ها را پیاده‌سازی نمی‌کند. گزینه package فعلاً مخصوص Go است و options map به معنی امکان ارسال فلگ دلخواه توسط کاربر نیست.

### قرارداد آداپتور و Registry

فایل [language.go](../../internal/language/language.go) این Interface واقعی را تعریف می‌کند:

```go
type Adapter interface {
    ID() string
    Extensions() []string
    ValidateTarget(string) error
    Generate(Request) (Result, error)
}
```

ساختار `language.Request` دارای `FilePath, TestName, Comment string`، `Options map[string]string`، `Source []byte` و `FileExists bool` است. ساختار `language.Result` دارای `TestIdentifier string` و `Source []byte` است. آداپتور باید کل محتوای فایل حاصل را برگرداند، نه Patch. در صورت نیاز می‌تواند فایل‌های زمینه را بخواند (مثل فایل‌های مجاور در Go)، اما نباید فایل هدف یا فایل دیگری را بنویسد.

فایل [registry.go](../../internal/language/registry.go) آداپتورها را با شناسه و پسوند یکتا نگه می‌دارد. شناسه خالی یا تکراری، نبود پسوند، پسوند بدون نقطه یا غیر lowercase و برخورد پسوندها رد می‌شوند. انتخاب بر اساس آخرین پسوند lowercase است. شناسه صریح باید ثبت شده و با پسوند سازگار باشد. فهرست زبان‌ها مرتب می‌شود. بارگذاری پویا یا تشخیص خودکار فریم‌ورک وجود ندارد. هر پسوند به یک آداپتور وصل می‌شود؛ برای زبان‌ها یا فریم‌ورک‌های دارای پسوند مشترک ابتدا تصمیم معماری لازم است.

### آداپتور Go

فایل [adapter.go](../../internal/language/golang/adapter.go) آداپتور مرجع را پیاده‌سازی می‌کند و [naming.go](../../internal/language/golang/naming.go) تابع `Normalize` را دارد.

۱. `ValidateTarget` فقط نام فایل با پایان `_test.go` را قبول می‌کند.

۲. `Normalize` شناسه معتبر تست Go را در شرایط تعریف‌شده حفظ می‌کند یا از بخش‌های حروف و ارقام نام `Test...` می‌سازد.

۳. برای فایل موجود، `parser.ParseFile` روی snapshot دریافتی اجرا می‌شود و پکیج و کامنت‌ها حفظ می‌شوند. گزینه پکیج متناقض خطاست. برای فایل جدید، `packageName` ابتدا گزینه صریح را اعتبارسنجی می‌کند، یا از پکیج فایل‌های عادی Go، سپس تست‌های مجاور و در نهایت نام پوشه استفاده می‌کند. ابهام یا نام نامعتبر خطاست.

۴. در scope سطح فایل و اعلان توابع، برخورد نام بررسی می‌شود. تابع `checkDuplicates` تست‌های عادی بدون محدودیت build از همان پکیج را نیز بررسی می‌کند. فایل‌های دارای tag یا پسوند پلتفرم کنار گذاشته می‌شوند و فایل مجاور غیرقابل Parse در این بررسی نادیده گرفته می‌شود. این بررسی جایگزین تحلیل کامل build نیست.

۵. import مربوط به `testing` پیدا می‌شود؛ alias معتبر موجود استفاده می‌شود، یا import جداگانه بعد از اعلان package اضافه می‌شود. alias خالی یا نقطه‌ای، چند import از testing و برخورد نام‌های قابل تشخیص رد می‌شوند.

۶. نام و خطوط توضیح با `singleLine` پاک‌سازی و تابع تست بومی با TODO و `t.Fatal("test not implemented")` اضافه می‌شود. هیچ setup، Assertion، Mock یا کد محصولی اختراع نمی‌شود.

۷. `go/format.Source` اجرا و سورس حاصل دوباره Parse می‌شود. کل محتوای قالب‌بندی‌شده و شناسه برگردانده می‌شود. نحو بررسی می‌شود، نه کامپایل یا درستی نوع‌ها.

### لایه Filesystem

فایل [filesystem.go](../../internal/filesystem/filesystem.go) مسئول تمام عملیات نوشتن فایل هدف است.

- `Read` با `os.Lstat` فایل را بررسی می‌کند، برای مسیر ناموجود snapshot خالی برمی‌گرداند، symlink و فایل غیرعادی را رد می‌کند و برای فایل موجود بایت‌ها و اطلاعات آن را نگه می‌دارد.
- `Write` والدهای ناموجود را می‌سازد، فایل موقت با نام تصادفی در همان پوشه را به‌صورت انحصاری باز می‌کند، در صورت وجود فایل قبلی بیت‌های مجوز آن را حفظ می‌کند و عملیات write، sync و close را انجام می‌دهد.
- دوباره مقصد را می‌خواند و وجود، هویت، بایت‌ها و mode آن را با snapshot اولیه مقایسه می‌کند؛ در صورت تغییر، خطا می‌دهد.
- برای فایل جدید `os.Link` مانع بازنویسی مقصد موجود می‌شود؛ برای فایل موجود `os.Rename` جایگزینی را انجام می‌دهد. حذف فایل موقت با defer انجام می‌شود.

این اقدامات محافظتی‌اند، نه مرز امنیتی کامل یا تراکنش. مسیر والد می‌تواند symlink داشته باشد. بین بررسی نهایی و rename امکان race وجود دارد؛ هم‌زمان روی یک فایل ننویسید. ساخت فایل جدید به hard link نیاز دارد؛ رفتار rename و اتمیک بودن در پلتفرم‌ها و فایل‌سیستم‌های مختلف متفاوت است. بیت‌های مجوز در صورت پشتیبانی حفظ می‌شوند، ولی مالکیت، ACL، ویژگی‌های توسعه‌یافته، هویت hard link و دوام داده در قطع برق تضمین نمی‌شوند. خطای نوشتن ممکن است پوشه جدید را باقی بگذارد. Dry-run خواندن و تولید را انجام می‌دهد، اما `Write` را فراخوانی نمی‌کند و مجوز نوشتن بررسی نمی‌شود.

## تست‌ها، نسخه و انتشار

- [تست‌های CLI](../../internal/cli/cli_test.go): ایجاد و افزودن، استفاده نادرست، زبان پشتیبانی‌نشده و dry-run بدون ایجاد پوشه.
- [تست‌های Core](../../internal/core/core_test.go): ایجاد و افزودن، رد تکرار بدون تغییر فایل، سورس نامعتبر و پیش‌نمایش.
- [تست‌های Registry](../../internal/language/registry_test.go)، [آداپتور](../../internal/language/golang/adapter_test.go) و [نام‌گذاری](../../internal/language/golang/naming_test.go): انتخاب و برخوردها، پکیج و import در Go و نام‌گذاری.
- [تست‌های Filesystem](../../internal/filesystem/filesystem_test.go): مجوز، snapshot قدیمی، symlink و فایل غیرعادی و پاک شدن فایل موقت.
- [تست‌های End-to-End](../../cmd/testgen/e2e_test.go): ساخت و اجرای باینری واقعی، تأیید شکست عمدی، افزودن و رد تکرار، جایگزینی Placeholderها با Assertion و بررسی موفقیت، و اطلاعات نسخه تزریق‌شده.

در checkout مخزن با Go 1.27 یا بالاتر:

```sh
go fmt ./...
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
go build ./cmd/testgen
```

دستور `make check`، vet، تست، race test و بررسی قالب‌بندی را انجام می‌دهد. [CI](../../.github/workflows/ci.yml) روی Linux، macOS و Windows اجرا می‌شود. فایل [version.go](../../internal/version/version.go) اطلاعات ساخت را نگه می‌دارد. [گردش کار انتشار](../../.github/workflows/release.yml) تگ را اعتبارسنجی می‌کند، شش باینری مستقل با نسخه و commit تزریق‌شده از طریق linker می‌سازد، Skill انگلیسی را با نام `SKILL.md` کپی می‌کند، چک‌سام‌ها را بررسی می‌کند، Release پیش‌نویس ایجاد کرده و پس از تأیید نام فایل‌ها آن را منتشر می‌کند.

## مرز توسعه

هر زبان جدید در زیرپکیجی مستقل زیر `internal/language/` قرار می‌گیرد، همان قرارداد آداپتور را پیاده‌سازی می‌کند و در CLI صریحاً ثبت می‌شود. نحو و قواعد فریم‌ورک در آداپتور و ذخیره‌سازی و dry-run در Core/Filesystem باقی می‌مانند. لایه مشترک فقط در صورت نیاز اثبات‌شده تغییر کند. مراحل دقیق مشارکت در [افزودن زبان](adding-a-language.md) آمده است.
