# Changelog

Every version has an English and a Bulgarian list. The app shows the list of
a new version before it updates, and once after updating.

## 4.29.0 — 2026-12-21

### English
#### New section: OLED
Test your monitor, then give it the settings that suit what you do. It is made for OLED, and works with any monitor. In the menu under Graphics card, in the Gaming and PC health focus, and in the search (Ctrl+K → "Test the monitor").

#### The screen at a glance
- For each screen: whether it is an OLED, size, resolution, refresh rate, HDR, bits per colour, the brightest it can go, the year it was made and how it is connected.
- The app reads this from the monitor itself (its EDID) and knows most OLED models by name. When a monitor does not say, you can: "It is OLED" is remembered for that monitor.
- It tells you when the picture is not at the native resolution or the refresh rate is below the highest.

#### Panel test
- **11 patterns over the whole screen**, about 2 minutes: black, white, red, green, blue, gray, near black, gradients, the darkest you can see, text and motion. The window covers the taskbar and every corner, on whichever screen you choose, and goes back exactly to where it was.
- **You mark, the app explains.** No program can see what a panel really shows, so you click on what looks wrong: a dot, a line, a shadow or a tinted patch. From the colours it shows on, the app says what it is: dead pixel, dead subpixel, stuck pixel, faulty line, shadow, tint — or probably just dust.
- **Burn-in is told apart from a temporary shadow.** The first time, a shadow is called possibly temporary, with what to do. If it is still in the same place in the next test, it is shown as burn-in, with the warranty to check.
- **A map of the screen** with the marked places, the date, and what is new since the previous test. The last 5 tests of each monitor are kept.
- It counts the frames the screen really draws and says when they are fewer than the refresh rate set.
- Everything by keyboard: Space — next, arrows — back and moving the panel, H — hide it, Esc — stop.

#### The best settings for seven uses
- **Every day, Games, Competitive games, Films and series, Streams and video, Work and text, Panel care.** Each has its own list, with why next to every setting, what it is now and what it will be.
- **Apply all** with one button, or **Apply selected** with only what you tick. What is already right is shown as done and left alone.
- **Refresh rate**: the highest for games; for films the highest that divides by 24, for streams by 60, so motion is even. It asks to be kept and goes back by itself after 15 seconds.
- **HDR** on for games and films, off for the rest. **Brightness** set in the monitor itself (DDC/CI), as a starting point for a normally lit room.
- **Put back as it was** returns everything this page changed: refresh rate, HDR, brightness and tweaks. What you had already set yourself stays.
- If something cannot be changed, the reason is next to it and the rest still goes on.
- **In the monitor's own menu**: a checklist of what Windows cannot set (pixel shift, pixel refresh, logo dimming, uniform brightness, HDR mode, colour temperature, RGB range, Adaptive Sync), chosen for the use, to tick off as you do it.

#### Eight new tweaks
Also in Tweaker, each with an exact undo:
- Hide the taskbar by itself · Turn the screen off after 5 minutes · Black desktop (your picture is kept and comes back) · Hide the desktop icons
- Grayscale font smoothing (removes the coloured edges on OLED letters) · Auto HDR for games · Variable refresh rate for more games · HDR for video in apps
- The black desktop leaves a slideshow, Spotlight or a picture for each screen alone: Windows does not let those be put back exactly.

#### Fixed
- Turning off "Optimizations for windowed games" put back the whole DirectX setting as it once was, together with other choices made since. It now touches only its own part, also when it was turned on by an older version.

#### Good to know
- Brightness needs DDC/CI turned on in the monitor's menu; laptop panels and some docks do not have it. The page then says what to set by hand.
- Not tried on a real OLED monitor: the full screen, the colours to the last corner and the tweaks are tested on a real Windows machine, which has neither HDR nor a monitor with DDC/CI.

### Български
#### Нов раздел: OLED
Тествай монитора си и му дай настройките, които подхождат на това, което правиш. Направен е за OLED, но работи с всеки монитор. В менюто е под „Видеокарта“, във фокусите „Игри“ и „Здраве на PC“, и в търсенето (Ctrl+K → „Тествай монитора“).

#### Екранът с един поглед
- За всеки екран: дали е OLED, размер, резолюция, честота, HDR, битове на цвят, най-високата яркост, годината на производство и как е свързан.
- Програмата чете това от самия монитор (неговия EDID) и познава повечето OLED модели по име. Когато мониторът не казва, може ти: „OLED е“ се помни за този монитор.
- Казва ти, когато картината не е на родната си резолюция или честотата е под най-високата.

#### Тест на панела
- **11 картини на цял екран**, около 2 минути: черно, бяло, червено, зелено, синьо, сиво, почти черно, преливания, най-тъмното, което виждаш, текст и движение. Прозорецът покрива лентата и всеки ъгъл, на екрана, който избереш, и се връща точно където беше.
- **Ти отбелязваш, програмата обяснява.** Никоя програма не може да види какво наистина свети панелът, затова щракваш върху това, което изглежда нередно: точка, линия, сянка или петно с друг цвят. От цветовете, на които се вижда, програмата казва какво е: мъртъв пиксел, мъртъв подпиксел, светещ пиксел, повредена линия, сянка, оттенък — или вероятно просто прашинка.
- **Изгарянето се различава от временна сянка.** Първия път сянката се нарича „може да е временна“ и пише какво да направиш. Ако при следващия тест е на същото място, показва се като изгаряне, с гаранцията, която да провериш.
- **Карта на екрана** с отбелязаните места, датата и какво е ново след предишния тест. Пазят се последните 5 теста на всеки монитор.
- Брои колко кадъра наистина рисува екранът и казва, когато са по-малко от зададената честота.
- Всичко става и с клавиатура: интервал — напред, стрелки — назад и местене на панела, H — скрива го, Esc — спира.

#### Най-добрите настройки за седем употреби
- **Всеки ден, Игри, Състезателни игри, Филми и сериали, Стриймове и видео, Работа и текст, Пазене на панела.** Всяка има свой списък, с причина до всяка настройка, какво е сега и какво ще стане.
- **Приложи всички** с един бутон или **Приложи избраните** само с това, което си отметнал. Каквото вече е наред, се показва като готово и не се пипа.
- **Честота**: най-високата за игри; за филми най-високата, която се дели на 24, за стриймове на 60, за да е равно движението. Иска потвърждение и се връща сама след 15 секунди.
- **HDR** — включен за игри и филми, изключен за останалото. **Яркостта** се слага в самия монитор (DDC/CI) като начална точка за нормално осветена стая.
- **Върни както беше** връща всичко, което тази страница е променила: честота, HDR, яркост и настройки. Каквото си бил сложил сам, остава.
- Ако нещо не може да се смени, причината е до него, а останалото продължава.
- **В менюто на самия монитор**: списък с това, което Windows не може да зададе (изместване и опресняване на пикселите, затъмняване на лога, равномерна яркост, режим на HDR, цветова температура, обхват на RGB, Adaptive Sync), подбран според употребата, за отмятане.

#### Осем нови настройки
Има ги и в Tweaker, всяка с точно връщане:
- Скривай лентата сама · Изключвай екрана след 5 минути · Черен работен плот (картинката ти се пази и се връща) · Скрий иконите на работния плот
- Сиво изглаждане на шрифта (маха цветните ръбове по буквите при OLED) · Auto HDR за игри · Променлива честота и за други игри · HDR за видео в приложения
- Черният работен плот не пипа слайдшоу, Spotlight или различна картинка на всеки екран: Windows не дава те да се върнат точно.

#### Поправено
- Изключването на „Оптимизации за игри в прозорец“ връщаше цялата настройка на DirectX такава, каквато е била някога, заедно с други избори, направени после. Сега пипа само своята част, и когато е била включена от по-стара версия.

#### Добре е да знаеш
- За яркостта трябва DDC/CI да е включен в менюто на монитора; екраните на лаптопи и някои докинг станции го нямат. Тогава страницата казва какво да сложиш на ръка.
- Не е пробвано на истински OLED монитор: целият екран, цветовете до последния ъгъл и настройките са тествани на истинска Windows машина, която няма нито HDR, нито монитор с DDC/CI.

## 4.28.5 — 2026-12-20

### English
#### Why the app took so much memory — and what changed
- Measured on a real Windows machine, 10 seconds after opening: the app itself (Go) took about 40–50 MB and the window (WebView2) about 200 MB. The biggest part was neither: **six PowerShell processes** the start page started at once to read the drives, the disks' health, the restore points, the boot time, the battery and the system information — about 65–120 MB each, 312–401 MB together, plus the processor time to start each one (on a weak PC about a second each). Rust would not have helped here: the code was not the problem, the six programs it started were.
- **Drives without PowerShell**: the list of drives (letter, name, size, free space, which disk, SSD or HDD) is now read straight from Windows: under a millisecond instead of 1.6–7 seconds on the test machines, with the same letters, names, sizes and disks (checked against the old PowerShell result). SSD or HDD is told the way Windows' own Optimize Drives does it (whether the disk has a seek delay, else whether it takes TRIM) — on the test machines that also answered where PowerShell said only "unspecified".
- **No PowerShell for the battery on a desktop**: when Windows says there is no battery, the app no longer starts a PowerShell to find that out.
- **At most two background PowerShells at a time**: the disk health, restore points, boot time, battery and system information reads now wait their turn instead of all starting together. Measured: at most 2 PowerShells at once instead of 6. How much memory that saves at its peak depends on which reads overlap (each PowerShell takes 65–250 MB depending on what it loads): in the test run with the final setting the open app peaked at 334 MB in its first 10 seconds, and at 517 MB a little later when two heavy reads overlapped; before, with six at once, 568–649 MB. Actions you start (an uninstall, a repair, a cleanup) never wait for these.
- **The window gives memory back when not in use**: while the app is minimized or hidden in the tray, WebView2 is asked to use less memory (its "low memory target"), and back to normal when it shows. Measured after minimizing for 20 seconds: WebView2 went from about 200 to 171 MB private, 439 to 314 MB in RAM (part of that is Chromium's own when a window is hidden; the two are not separated). An older WebView2 without this simply ignores it.

#### Faster updates — on slow and fast connections
- The update now downloads the program **packed (gzip)**: about 5.2 MB instead of 13.3 MB, so 2.6 times less to download. On a slow connection that is the difference between about 20 and 8 seconds (at 5 Mbit/s); unpacking takes about 65 ms.
- Checked twice: the packed file against the SHA-256 GitHub gives for it, and the unpacked program against the size and SHA-256 GitHub gives for the program itself; and it must be a Windows program. A broken or changed download is refused and never put in place.
- The release has both files. Older versions keep downloading the unpacked one as before; from this version on the app takes the packed one when it is there.

#### Measured on purpose, not changed
- The window's memory while it is open (about 200 MB for WebView2's six processes) is Chromium's own and stays the same in any language.
- The remaining PowerShell reads (disk health, restore points, boot time, system information) are next in line for native code; for now they only run two at a time.

### Български
#### Защо програмата взимаше толкова памет — и какво се промени
- Измерено на истински Windows 10 секунди след отваряне: самата програма (Go) взимаше около 40–50 MB, а прозорецът (WebView2) около 200 MB. Най-голямата част не беше нито едното: **шест процеса PowerShell**, които началната страница пускаше наведнъж, за да прочете дисковете, здравето им, точките за възстановяване, времето за стартиране, батерията и системната информация — по около 65–120 MB всеки, 312–401 MB общо, плюс процесорното време за старта на всеки (на слаб компютър около секунда всеки). Rust не би помогнал тук: проблемът не беше кодът, а шестте програми, които пускаше.
- **Дисковете без PowerShell**: списъкът с дискове (буква, име, размер, свободно място, кой диск, SSD или HDD) вече се чете направо от Windows: за под милисекунда вместо 1,6–7 секунди на тестовите машини, със същите букви, имена, размери и дискове (сверено със стария PowerShell резултат). SSD или HDD се познава както го прави самият Windows в „Оптимизиране на устройства" (дали дискът има закъснение при търсене, иначе дали поддържа TRIM) — на тестовите машини това отговори и там, където PowerShell казваше само „неуточнено".
- **Без PowerShell за батерията на настолен компютър**: когато Windows казва, че няма батерия, програмата вече не пуска PowerShell, за да разбере това.
- **Най-много два фонови PowerShell наведнъж**: четенето на здравето на дисковете, точките за възстановяване, времето за стартиране, батерията и системната информация вече чака реда си, вместо всички да тръгват заедно. Измерено: най-много 2 PowerShell едновременно вместо 6. Колко памет спестява това в пика зависи от това кои четения се застъпват (всеки PowerShell взима 65–250 MB според това какво зарежда): в тестовото пускане с окончателната настройка отворената програма стигна 334 MB в първите 10 секунди и 517 MB малко по-късно, когато се застъпиха две тежки четения; преди, с шест наведнъж, 568–649 MB. Действията, които ти пускаш (деинсталиране, поправка, почистване), никога не чакат тези четения.
- **Прозорецът връща памет, когато не се ползва**: докато програмата е минимизирана или скрита в системния трей, WebView2 е помолен да ползва по-малко памет („цел за ниска памет"), и обратно на нормално, когато се покаже. Измерено след 20 секунди минимизиране: WebView2 падна от около 200 на 171 MB лична памет, от 439 на 314 MB в RAM (част от това е собственото поведение на Chromium при скрит прозорец; двете не са разделени). По-стар WebView2 без тази възможност просто я пренебрегва.

#### По-бързи обновления — при бавна и при бърза връзка
- Обновлението вече сваля програмата **пакетирана (gzip)**: около 5,2 MB вместо 13,3 MB, тоест 2,6 пъти по-малко за сваляне. При бавна връзка това е разликата между около 20 и 8 секунди (при 5 Mbit/s); разпакетирането отнема около 65 ms.
- Проверява се двойно: пакетираният файл спрямо SHA-256, който GitHub дава за него, и разпакетираната програма спрямо размера и SHA-256, които GitHub дава за самата програма; и трябва да е програма за Windows. Повредено или подменено сваляне се отказва и никога не се слага на мястото на старата.
- Изданието има и двата файла. По-старите версии продължават да свалят непакетирания както досега; от тази версия нататък програмата взима пакетирания, когато го има.

#### Измерено нарочно, но не променено
- Паметта на прозореца, докато е отворен (около 200 MB за шестте процеса на WebView2), е на самия Chromium и остава същата на какъвто и език да е програмата.
- Останалите PowerShell четения (здраве на дисковете, точки за възстановяване, време за стартиране, системна информация) са следващите за замяна с вграден код; засега само вървят по две наведнъж.

## 4.28.4 — 2026-12-20

### English
#### Similar photos found faster — the second part in Rust
- To compare photos, the app takes a 64-bit fingerprint of each picture. It used to decode every JPEG at its full size (12 million pixels for a phone photo) to read just a few hundred points of it. Now a Rust reader decodes JPEGs at 1/8 of their size, which skips most of the work, and takes the same fingerprint from that.
- Measured on the Windows test machine: 22 ms instead of 54 ms per 7.7-megapixel JPEG (2.4x). In tests here: 18 instead of 79 ms for a 12-megapixel photo (4.3x), 68 instead of 164 ms for a progressive one (2.4x). It helps most on fast disks (SSD) and on weak processors; on a slow hard disk, reading the files stays the limit.
- The fingerprints agree with the old ones: on photo-like pictures bit for bit, at full size, at half size, progressive JPEG and a PNG copy alike — so a JPEG and its PNG copy are still found together.
- Safe with broken files: the Rust reader runs on its own thread with its own stack, so a broken picture ends only that thread, never the app. 3,000 deliberately damaged JPEGs were tried: 1,858 read, 1,142 refused, no crash. Pictures over 64 MB or 150 megapixels, PNG, GIF and CMYK JPEGs, and anything the Rust reader refuses go to the Go reader as before.
- The whole-file hash from 4.28.3 measured again on another Windows test machine: 6,155 against 1,199 MB/s (5.1x; 2.6x on the first one — it depends on the processor).
- Not moved to Rust, on purpose: the window (WebView2 draws it whatever the language), the scans of the disk and the registry (the disk and Windows are the limit there, not the code), the speed test (its scores must stay comparable with earlier ones) and the thumbnails of the found photos (only a few per search).

### Български
#### Подобните снимки се намират по-бързо — втората част на Rust
- За да сравнява снимки, програмата снема 64-битов отпечатък от всяка. Досега декодираше всеки JPEG в пълния му размер (12 милиона пиксела за снимка от телефон), само за да прочете няколкостотин точки от него. Сега Rust декодира JPEG в 1/8 от размера, което прескача повечето работа, и снема същия отпечатък от него.
- Измерено на тестовата Windows машина: 22 ms вместо 54 ms за JPEG от 7,7 мегапиксела (2,4 пъти). В тестовете тук: 18 вместо 79 ms за снимка от 12 мегапиксела (4,3 пъти), 68 вместо 164 ms за прогресивна (2,4 пъти). Най-много помага при бързи дискове (SSD) и слаби процесори; при бавен твърд диск границата остава четенето на файловете.
- Отпечатъците съвпадат със старите: при снимки, подобни на истински, бит по бит — в пълен размер, в половин, при прогресивен JPEG и при PNG копие, така че JPEG и неговото PNG копие пак се намират заедно.
- Безопасно с повредени файлове: Rust четецът работи в собствена нишка със собствен стек, така че повредена снимка спира само нея, никога програмата. Пробвани са 3 000 нарочно повредени JPEG: 1 858 прочетени, 1 142 отказани, нито един срив. Снимки над 64 MB или 150 мегапиксела, PNG, GIF и CMYK JPEG, както и всичко, което Rust откаже, отиват към Go четеца както досега.
- Хешът на цели файлове от 4.28.3, измерен отново на друга тестова Windows машина: 6 155 срещу 1 199 MB/s (5,1 пъти; 2,6 пъти на първата — зависи от процесора).
- Нарочно не е на Rust: прозорецът (WebView2 го рисува, на какъвто и език да е програмата), сканирането на диска и регистъра (там границата е дискът и Windows, не кодът), тестът за скорост (резултатите му трябва да остават сравними със старите) и миниатюрите на намерените снимки (само няколко на търсене).

## 4.28.3 — 2026-12-20

### English
#### Duplicates found faster — the first part in Rust
- The duplicate finder's heaviest step (reading every candidate file whole and fingerprinting it) now runs in a small Rust module with BLAKE3 instead of Go's SHA-256. Measured on the Windows test machine: 3,928 MB/s instead of 1,494 MB/s (2.6x). On older processors without the SHA instructions the gap is bigger: about 2,200 against 410 MB/s per core (about 5x, measured with those instructions turned off).
- BLAKE3 is as safe as SHA-256 for telling identical files apart, and the same file gives the same result on every processor.
- The module is built into the app. If it cannot be loaded, the app uses SHA-256 as before, so nothing breaks.
- The rest of the app is unchanged: the disk is still the limit for most of the work, and Rust would not speed up the window itself.
- The window can be dragged by its top during the whole opening screen again (it did not respond during the last ~0.7 s).

### Български
#### Дубликатите се намират по-бързо — първата част на Rust
- Най-тежката стъпка в търсенето на дубликати (четенето на всеки кандидат файл изцяло и снемането на отпечатък) вече върви в малък модул на Rust с BLAKE3 вместо SHA-256 на Go. Измерено на тестовата Windows машина: 3 928 MB/s вместо 1 494 MB/s (2,6 пъти). На по-стари процесори без SHA инструкциите разликата е по-голяма: около 2 200 срещу 410 MB/s на ядро (около 5 пъти, мерено с изключени такива инструкции).
- BLAKE3 е също толкова сигурен като SHA-256 за различаване на еднакви файлове, а един и същ файл дава един и същ резултат на всеки процесор.
- Модулът е вграден в програмата. Ако не може да се зареди, програмата ползва SHA-256 както досега, така че нищо не се чупи.
- Останалото в програмата не е пипано: за повечето работа границата е дискът, а Rust не би ускорил самия прозорец.
- Прозорецът пак може да се влачи за горния край през целия начален екран (последните ~0,7 s не реагираше).

## 4.28.2 — 2026-12-11

### English
#### A shorter opening screen
- The opening screen (the logo that fills with liquid and flies into the title bar) is back, but much shorter: about 2 seconds in all instead of about 8, and never longer than that even if the first scan is slow. The first scan goes on behind it.
- The Focus question comes right after it; the "what's new" list and the update check wait for the answer, so nothing stacks on top.
- Includes 4.28.1 and 4.28.0: lighter when idle, the Clean now button after a scan, the menu measured once per frame.

### Български
#### По-кратък начален екран
- Началният екран (логото, което се пълни с течност и отлита към заглавната лента) се връща, но е много по-кратък: около 2 секунди общо вместо около 8 и никога повече, дори първото сканиране да е бавно. То продължава отзад.
- Въпросът за Фокус идва веднага след него; списъкът „Какво е новото" и проверката за обновление чакат отговора, за да не се трупат отгоре.
- Включва 4.28.1 и 4.28.0: по-леко в покой, бутонът „Clean now" след сканиране, менюто се мери веднъж на кадър.

## 4.28.1 — 2026-12-11

### English
#### Lighter when idle
- With the window just open on the start page, the app used about half of the processor time it did before (measured in the browser test: about 46 → 24 ms per second, and 17 → 7 page layouts per second). It matters most on old PCs.
- The loading shimmer and the menu's marker now move as layers instead of repainting a background on every frame.
- The live gauges and bars on the start page move only when the value changes visibly (the numbers beside them stay exact), and a little faster.
- Not measured on Windows itself: the numbers are from Chromium.

### Български
#### По-леко в покой
- Когато прозорецът просто стои отворен на началната страница, програмата ползва около два пъти по-малко процесорно време от преди (измерено в теста в браузъра: около 46 → 24 ms за секунда и 17 → 7 оформления на страницата за секунда). Най-много значи на стари компютри.
- Блясъкът при зареждане и маркерът в менюто вече се движат като слоеве, а не прерисуват фон на всеки кадър.
- Живите кръгчета и ленти на началната страница се движат само когато стойността се променя видимо (числата до тях остават точни) и малко по-бързо.
- Не е мерено на самия Windows: числата са от Chromium.

## 4.28.0 — 2026-12-11

### English
#### Opens at once
- No more opening screen: the window shows the working app right away and the first scan runs behind it. In the browser test the app was ready after about 0.3 s instead of about 7.9 s. The title bar can be dragged while it paints.
- The Focus question comes first; the "what's new" list and the update check wait until it is answered, so nothing stacks on top of it.
- A smaller page: the opening animation's code and styles are gone.
- Faster on old PCs: the menu is measured once per frame instead of seven times while starting. With the processor slowed 6 times (a test of an old PC) the app showed after about 2.3 s instead of 3.3 s.

### Български
#### Отваря се веднага
- Няма повече начален екран: прозорецът показва работещата програма веднага, а първото сканиране върви отзад. В теста в браузъра програмата беше готова за около 0,3 s вместо за около 7,9 s. Заглавната лента може да се влачи, докато се рисува.
- Първо идва въпросът за Фокус; списъкът „Какво е новото" и проверката за обновление чакат отговора, за да не се трупат върху него.
- По-малка страница: кодът и стиловете на началната анимация са махнати.
- По-бързо на стари компютри: менюто се мери веднъж на кадър, а не седем пъти при стартиране. При процесор, забавен 6 пъти (проба за стар компютър), програмата се показа за около 2,3 s вместо 3,3 s.

## 4.27.0 — 2026-11-24

### English
#### Focus — the app asks what you will use it for
- At every start: **All**, **Cleanup**, **Tweaks & speed**, **PC health**, **Gaming** or **Easy**. The menu shows only that focus's sections (with their group titles), the app opens on its start page (Cleanup → Cleanup, Tweaks & speed → Tweaker, Gaming → Game mode, the others → PC health)
- The start page's four big actions follow the focus: Cleanup — Clean, Free RAM, Duplicates, What takes space; Tweaks & speed — Tweaks, Debloat, Startup, Drives; PC health — Check, Updates, Viruses, Blue screens; Gaming — Game mode, Free RAM, Graphics card, Ping. They say where things stand (tweaks on, programs at startup, things to look at)
- "Now:" on the start page also tells what matters for the focus (tweaks on, programs at startup, game mode on or off)
- The question: big cards, keys 1–6, Esc keeps the last choice (it is marked), "Ask me at every start" right there
- The Focus button at the top of the menu (it replaces the Easy/Full switch) changes it any time; also in Settings and in the search (Ctrl+K: "Focus: Gaming")
- A section outside the focus opened from the search or a link shows in the menu while it is open
- Favourite sections always stay in the menu; Easy is the Easy view of before, All is Full
- The first time a focus is chosen, a short tip says where to begin
- Settings → "Ask for the focus at every start": off — the app starts with the last choice

#### Easier to use
- Undo right in the message after a tweak or a startup change — one click takes it back
- F1: help — every key, and how the app is laid out (also in the search)
- The keys list in Settings has F1, Ctrl+B, Ctrl+D and Alt+← / →
- A file made with "Move to another PC" carries the focus, the density and the favourites too

#### Fixed
- A double click on a virus scan said "Failed" while the scan ran; a double click on the speed test started and at once stopped it
- 13 old texts that a newer one replaced were removed (no more two texts for one place)
- The menu's fitting counted sections that are not shown, so the buttons became smaller than needed in a low window
- In a narrow window (or the icons-only menu) the group titles showed as cut words ("CL…", "SY…") instead of thin lines

#### Checked
- Every page, in both languages, dark and light, at three window sizes: nothing cut or spilling out, every icon button has a name
- Every page under 30 test situations (no administrator, no internet, no graphics card, an AMD card, a pending restart, Windows Update off, a hot or failing drive and more), in both languages: no errors, no "undefined" or "NaN" anywhere
- The whole page code and the Go code through linters: no undefined names, no unsafe code

### Български
#### Фокус — програмата пита за какво ще я ползваш
- При всяко пускане: **Всичко**, **Почистване**, **Туийкове и скорост**, **Здраве на компютъра**, **Игри** или **Лесно**. Менюто показва само разделите на фокуса (със заглавията на групите им), а програмата се отваря на началната му страница (Почистване → Почистване, Туийкове и скорост → Tweaker, Игри → Режим „Игри“, другите → Здраве на компютъра)
- Четирите големи действия на началния екран следват фокуса: Почистване — Почисти, Освободи RAM, Дубликати, Какво заема място; Туийкове и скорост — Туийкове, Debloat, Стартиране, Дискове; Здраве — Проверка, Обновления, Вируси, Сини екрани; Игри — Режим „Игри“, Освободи RAM, Видеокарта, Пинг. И казват докъде са нещата (включени туийкове, програми при стартиране, неща за преглед)
- „Сега:“ на началния екран казва и какво е важно за фокуса (включени туийкове, програми при стартиране, Режим „Игри“ вкл./изкл.)
- Въпросът: големи карти, клавиши 1–6, Esc оставя последния избор (той е отбелязан), „Питай ме при всяко пускане“ е точно там
- Бутонът „Фокус“ горе в менюто (на мястото на превключвателя Лесен/Пълен) сменя избора по всяко време; също в Настройки и в търсенето (Ctrl+K: „Фокус: Игри“)
- Раздел извън фокуса, отворен от търсенето или от връзка, се вижда в менюто, докато е отворен
- Любимите раздели винаги остават в менюто; Лесно е досегашният Лесен изглед, Всичко — Пълният
- Първия път, когато избереш даден фокус, кратък съвет казва откъде да започнеш
- Настройки → „Питай за фокуса при всяко пускане“: изключено — програмата тръгва с последния избор

#### По-лесно
- „Върни“ направо в съобщението след туийк или промяна в стартирането — един клик и е както беше
- F1: помощ — всички клавиши и как е подредена програмата (и в търсенето)
- Списъкът с клавиши в Настройки има F1, Ctrl+B, Ctrl+D и Alt+← / →
- Файлът от „Пренеси на друг компютър“ носи и фокуса, плътността и любимите

#### Оправено
- Двоен клик на сканиране за вируси казваше „Неуспешно“, докато сканирането върви; двоен клик на теста за скорост го пускаше и веднага спираше
- Махнати са 13 стари текста, които по-нов беше заменил (вече няма по два текста за едно място)
- Нагласянето на менюто броеше и разделите, които не се виждат, затова в нисък прозорец бутоните ставаха по-малки от нужното
- В тесен прозорец (или в менюто само с икони) заглавията на групите се виждаха като отрязани думи („ПО…“, „СИ…“) вместо като тънки линии

#### Проверено
- Всяка страница, на двата езика, в тъмна и светла тема, в три размера на прозореца: нищо отрязано или излизащо, всеки бутон с икона има име
- Всяка страница при 30 тестови ситуации (без администратор, без интернет, без видеокарта, AMD карта, чакащ рестарт, изключен Windows Update, горещ или повреден диск и др.), на двата езика: без грешки, без „undefined“ или „NaN“ никъде
- Целият код на интерфейса и Go кодът — през линтери: без недефинирани имена, без опасен код

## 4.26.0 — 2026-11-20

### English
#### Fixed
- Settings that went back to their defaults after a restart are now kept: the light theme (it even came back as Graphite with a green accent), favourites, the icons-only menu, the density, "Start hidden in the tray", "Keep only the app's newest 3 restore points", the weekly look-over, the quiet background and the power profile (Balanced / Games / Saver). Settings the app does not know (written by another version) stay in the file
- The internet speed box on Network was in English until the page was drawn again
- A preview said "freed so far" while it deletes nothing — it now says "found so far"
- Drive health on Optimize: the labels were cut ("Темпе…", "Износ…") — now whole, two by two
- Drive cards with a warning or a problem lost their coloured edge in the new look — it is back (Check cards too)
- The light theme: the logo in the title bar was invisible, the charts' bright lines were lost on white
- The menu's foot cut "Administrator" short
- Easy view: a favourite that Easy does not show left a lone "Favourites" title
- The start page was drawn again every 4 seconds: the hero flickered under the pointer and its buttons lost the keyboard focus — now only when something in it changed
- Restore Center: "Startup промени" in Bulgarian is now "Промени в стартирането"

#### New
- Theme Auto: follows Windows' light or dark apps setting, and changes with it
- Updates — hide an update (like Microsoft's "Show or hide updates" tool): Windows does not offer or install it until you show it again. Handy for a driver that causes trouble. Hidden updates are listed with a Show button
- Updates — remove an installed update that causes trouble, from the history: monthly cumulative updates through DISM (wusa cannot remove them since they come with the servicing stack), others through wusa; it asks first, offers a restore point, and says when a restart is needed
- The tray menu: Check for Windows updates, with a notification of what was found
- The start page: the health score over the last 30 days under the ring, with the change (+12 in 5 days)
- History of changes: search, and Save as a file (for support, a forum or to keep); a History button in the Restore Center
- The command palette (Ctrl+K): Light / Dark / Auto theme, compact density, the icons-only menu, pin or unpin the open page, History of changes
- Shortcuts: Ctrl+B the icons-only menu, Ctrl+D pin the open page to the favourites (listed in Settings with Alt+← / → too)
- Settings — Default settings: every setting back to how the app came (the language, the history, the tweaks and the space freed stay)
- Cleanup: OneDrive's logs (they can grow to hundreds of MB) — the synced files and the settings are never touched; part of the automatic cleanup

### Български
#### Оправено
- Настройки, които се връщаха по подразбиране след рестарт на програмата, вече се пазят: светлата тема (дори се връщаше като Графит със зелен цвят), любимите, менюто само с икони, плътността, „Тръгвай скрита в трея“, „Пази само последните 3 точки на програмата“, седмичната проверка, тихият фон и режимът (Баланс / Игри / Пестене). Настройки, които програмата не познава (записани от друга версия), остават във файла
- Полето за скоростта на интернета в „Мрежа“ беше на английски, докато страницата не се начертае отново
- Прегледът казваше „освободени до момента“, а не трие нищо — сега пише „намерени до момента“
- Здравето на дисковете в „Оптимизация“: надписите бяха отрязани („Темпе…“, „Износ…“) — сега са цели, по два на ред
- Картите на дискове с предупреждение или проблем губеха цветната си рамка в новия вид — върната е (и в Проверката)
- Светлата тема: логото в заглавната лента не се виждаше, ярките линии на графиките се губеха на бялото
- Долу в менюто „Администратор“ се режеше
- Лесен изглед: любим раздел, който Лесният не показва, оставяше самотно заглавие „Любими“
- Началният екран се начертаваше наново на всеки 4 секунди: горната част примигваше под мишката, а бутоните губеха фокуса от клавиатурата — сега само когато нещо в нея се е променило
- Център за възстановяване: „Startup промени“ вече е „Промени в стартирането“

#### Ново
- Тема Авто: следва светлия или тъмния режим на Windows и се сменя заедно с него
- Обновления — скрий обновление (като инструмента на Microsoft „Show or hide updates“): Windows не го предлага и не го инсталира, докато не го покажеш отново. Удобно за драйвер, който прави проблеми. Скритите се виждат в списък с бутон „Покажи“
- Обновления — премахни инсталирано обновление, което прави проблеми, от историята: месечните кумулативни — през DISM (wusa не може да ги махне, защото идват със servicing stack), другите — през wusa; пита преди това, предлага точка за възстановяване и казва, когато трябва рестарт
- Менюто в трея: Провери за обновления на Windows, с известие какво е намерено
- Началният екран: оценката за последните 30 дни под кръга, с промяната (+12 за 5 дни)
- История на промените: търсене и „Запази като файл“ (за поддръжка, форум или за спомен); бутон „История на промените“ в Центъра за възстановяване
- Командите (Ctrl+K): Светла / Тъмна / Авто тема, компактна плътност, меню само с икони, закачи или махни отворената страница от любими, История на промените
- Клавиши: Ctrl+B меню само с икони, Ctrl+D закачи отворената страница в любими (в Настройки, заедно с Alt+← / →)
- Настройки — Начални настройки: всичко както при инсталиране (езикът, историята, туийковете и освободеното място остават)
- Почистване: логовете на OneDrive (могат да стигнат стотици MB) — синхронизираните файлове и настройките не се пипат; влизат и в автоматичното почистване

## 4.25.0 — 2026-11-14

### English
#### A new look
- The menu sits on the app's own background, with quiet group titles; cards have a soft fill instead of outlines; bigger, clearer page titles; one coloured action per place
- Favourites: the ☆ next to a section pins it to the top of the menu (click it again to put it back)
- An icons-only menu: the button at the bottom of the menu, next to Settings
- A new start page: a big health ring with your score, what to do now in a word each (junk, updates, a pending restart, memory, Check), four big actions (Clean, Free RAM, Game mode, Updates), then the live cards
- A light theme (Settings → Theme → Light)
- Density: Comfortable or Compact for more rows on the screen (Settings)
- A page's title row gets a soft edge once the page scrolls

#### New
- History of changes: everything the app changed on this PC, by day, newest first — tweaks, Debloat, startup, cleanups, updates and drivers, programs. The last tweak and every changed startup entry can be undone right there; each change opens its page or its full log
- Quick actions in the tray menu: Quick cleanup, Free up RAM and Game mode on/off without opening the window, with a notification of the result

#### Fixes
- Updates: a size Windows does not tell never reads "0.0 MB" any more — it says "size known while downloading", in the totals and on the Install button too; when the package's parts tell a size, that is shown
- One of a thing takes the singular everywhere: "1 update available", "1 file", "1 обновление", "1 файл"
- The window can be moved by holding the top while the loading screen shows

### Български
#### Нов вид
- Менюто е върху фона на самата програма, с тихи заглавия на групите; картите са с мек фон вместо рамки; по-големи и по-ясни заглавия на страниците; едно цветно действие на място
- Любими: ☆ до раздел го закачва най-горе в менюто (още един клик го връща на мястото му)
- Меню само с икони: бутонът долу в менюто, до Настройки
- Нов начален екран: голям кръг със здравето и оценката, какво да направиш сега с по една дума (боклук, обновления, чакащ рестарт, памет, Проверка), четири големи действия (Почисти, Освободи RAM, Режим „Игри“, Обновления) и под тях картите на живо
- Светла тема (Настройки → Тема → Светла)
- Плътност: Удобно или Компактно за повече редове на екрана (Настройки)
- Заглавният ред на страницата получава мека сянка, когато страницата се превърти

#### Ново
- История на промените: всичко, което програмата е променила на компютъра, по дни, най-новото отгоре — туийкове, Debloat, стартиране, почиствания, обновления и драйвери, програми. Последният туийк и всеки променен запис за стартиране се връщат направо оттам; всяка промяна отваря страницата си или пълния си лог
- Бързи действия в менюто на трея: Бързо почистване, Освободи RAM и Режим „Игри“ вкл./изкл., без да отваряш прозореца, с известие за резултата

#### Оправено
- Обновления: размер, който Windows не казва, вече никога не се показва като „0.0 MB“ — пише „размерът — при изтегляне“, и в сборовете, и на бутона за инсталиране; когато частите на пакета дават размер, той се показва
- Едно нещо е в единствено число навсякъде: „1 налично обновление“, „1 файл“, „1 update“, „1 file“
- Прозорецът може да се мести, като го хванеш отгоре, докато се показва екранът за зареждане

## 4.24.1 — 2026-11-13

### English
- Fixed: an update whose second try (after the Windows Update repair) never got to report back was counted neither as installed nor as failed — it now shows as failed, with its first error
- Fixed: stopping the install while an update waited for the repair lost it from the result
- Fixed: the progress bar jumped back to the start during the second try; it now stays where the update was
- Fixed: when the second try could not search Windows Update at all, the result said everything failed even though the first pass had installed updates
- Fixed: the confetti came out after a cleanup that freed nothing
- Fixed: after clicking the current theme, a later theme change from the keyboard opened the circle from the old click

### Български
- Оправено: обновление, чийто втори опит (след поправката на Windows Update) не успее да отговори, не се броеше нито за инсталирано, нито за неуспешно — сега се показва като неуспешно с първата си грешка
- Оправено: спирането на инсталирането, докато обновление чака поправката, го губеше от резултата
- Оправено: лентата на прогреса скачаше обратно в началото при втория опит; сега остава на мястото на обновлението
- Оправено: когато вторият опит изобщо не можеше да търси в Windows Update, резултатът казваше, че всичко е неуспешно, въпреки че първото минаване беше инсталирало обновления
- Оправено: конфетите излизаха и след почистване, което не е освободило нищо
- Оправено: след клик върху текущата тема по-късна смяна от клавиатурата отваряше кръга от стария клик

## 4.24.0 — 2026-11-13

### English
#### Cleanup
- New categories: Spotify (its built-in browser's cache — your downloaded songs stay), WhatsApp Desktop (both Store versions), Zoom (logs and its web cache), the Adobe media cache (Premiere, After Effects, Media Encoder — optional, rebuilt on the next open) and the Arc browser
- Files still in use: the report now offers "Delete at the next restart" — Windows removes them before anything opens them (only files inside the cleaned folders, never folders, needs administrator)
- Fixed: the total space freed so far was not saved — it started from zero on every start of the app
- Spotify, WhatsApp, Zoom and Arc can be part of the automatic cleanup
- The list comes in row by row after a scan; a cleaned category flashes green and its size pops; the size bars grow smoothly

#### Windows Update
- Fixed: an update could show as 90 GB. Windows reports for monthly updates the size of every variant of the package together; the app now shows what the PC really downloads (marked "~" when it is an estimate, or "size known while downloading" when Windows does not say)
- Self-repair: when an update fails to download or install with an error Windows Update recovers from (network drop, a broken or half download, missing files, a damaged component store), the app repairs Windows Update by itself — stops its services, empties the download cache, resets catroot2, runs DISM when the component store is damaged, starts the services again — and tries those updates once more, without you doing anything. The progress says what it is doing
- A failed download is now reported as failed straight away instead of trying to install a half download

#### Menu
- Every section of the menu is always shown — no more groups to open and close. When the window is too low the menu scrolls (a thin bar on hover) and keeps the open page in view
- In the narrow (icons only) mode the buttons shrink less, so all of them stay clickable

#### Animations
- A new celebration after a cleanup and other wins: a ring and confetti that flies up, spins and falls
- Changing the look (Carbon / Noir / Ocean) or the accent colour opens the new one as a circle from where you clicked
- Menu icons nudge under the pointer; toast icons pop in; the update in progress glows
- All of it follows Windows' "reduce motion" and the app's own setting

#### Fixes
- Tooltips keep a title the page changed while the pointer was on it (e.g. Maximize → Restore)
- Fixed: the update tab's sums (selected, per group) also counted the bogus 90 GB sizes

### Български
#### Почистване
- Нови категории: Spotify (кешът на вградения му браузър — свалените песни остават), WhatsApp Desktop (и двете версии от Store), Zoom (логове и уеб кеш), медийният кеш на Adobe (Premiere, After Effects, Media Encoder — по избор, прави се наново при следващо отваряне) и браузърът Arc
- Файлове, които се ползват: отчетът вече предлага „Изтрий при следващия рестарт“ — Windows ги маха, преди нещо да ги отвори (само файлове в почистваните папки, никога папки, иска администратор)
- Оправено: общото освободено място не се запазваше — започваше от нула при всяко пускане на програмата
- Spotify, WhatsApp, Zoom и Arc могат да са част от автоматичното почистване
- Списъкът се появява ред по ред след сканиране; почистена категория светва в зелено и размерът ѝ подскача; лентите с размера растат плавно

#### Windows Update
- Оправено: обновление можеше да се показва като 90 GB. За месечните обновления Windows дава размера на всички варианти на пакета заедно; сега програмата показва какво реално ще свали компютърът (с „~“, когато е приблизително, или „размерът — при изтегляне“, когато Windows не казва)
- Самопоправка: когато обновление не се свали или не се инсталира с грешка, от която Windows Update се възстановява (прекъсната мрежа, счупено или недовършено изтегляне, липсващи файлове, повредено хранилище на компонентите), програмата сама поправя Windows Update — спира услугите му, изчиства кеша за изтегляне, нулира catroot2, пуска DISM при повредено хранилище, пуска услугите отново — и опитва пак тези обновления, без да правиш нищо. Прогресът показва какво прави
- Неуспешно изтегляне вече се отчита веднага като неуспешно, вместо да се опитва да се инсталира недовършено изтегляне

#### Меню
- Всички раздели в менюто се виждат винаги — без групи за отваряне и затваряне. Когато прозорецът е нисък, менюто се превърта (тънка лента при посочване) и държи отворената страница видима
- В тесния режим (само икони) бутоните се смаляват по-малко, така че всички остават удобни за натискане

#### Анимации
- Нов празничен ефект след почистване и други успехи: кръг и конфети, които излитат, въртят се и падат
- Смяната на вида (Carbon / Noir / Ocean) или на цвета отваря новия като кръг от мястото на клика
- Иконите в менюто помръдват под мишката; иконите в известията изскачат; обновлението в процес свети
- Всичко следва „намалено движение“ на Windows и настройката на програмата

#### Оправено
- Подсказките запазват заглавие, което страницата е сменила, докато мишката е върху бутона (напр. Увеличи → Възстанови)
- Оправено: сборовете в „Обновления“ (избрани, по група) също броеха грешните 90 GB

## 4.23.0 — 2026-11-10

### English
- Quick actions on PC health: Clean, Free RAM, Game mode, Check and Updates, each with its current state, one click away
- Back and forward through the pages: buttons next to the PC's name, Alt + ← / →, and the mouse's side buttons
- Tooltips drawn by the app instead of Windows' grey ones
- One rhythm on every page: the same distance under the title, the same section titles, rows that light up under the pointer
- Debloat: tidier rows, and the bar at the bottom no longer shows the text under it
- Fixed: the Close button on Processes was cut off
- A clear ring on what has the keyboard focus

### Български
- Бързи действия в „Здраве на компютъра“: Почисти, Освободи RAM, Режим „Игри“, Проверка и Обновления, всяко с текущото си състояние, на един клик
- Назад и напред през страниците: бутони до името на компютъра, Alt + ← / → и страничните бутони на мишката
- Подсказки, рисувани от програмата, вместо сивите на Windows
- Един ритъм на всяка страница: еднакво разстояние под заглавието, еднакви заглавия на разделите, редове, които светват под мишката
- Debloat: по-подредени редове, а лентата отдолу вече не показва текста под нея
- Оправено: бутонът „Затвори“ в „Процеси“ беше отрязан
- Ясна рамка около това, което е на фокус от клавиатурата

## 4.22.3 — 2026-11-08

### English
- Fixed: Bring it back (the language switcher) said it worked even when Windows did not start the text input service, and the taskbar did not show the switcher again. Now it checks that the service runs, restarts Explorer so the switcher appears, and when Windows refuses, shows Windows' answer and what to try next (restart, then SFC/DISM on Repair)
- Check shows why a service failed, in Windows' own words

### Български
- Оправено: „Върни го“ (превключвателят за езика) казваше, че е станало, дори когато Windows не пуска услугата за въвеждане на текст, а лентата на задачите не показваше превключвателя отново. Сега проверява дали услугата работи, рестартира Explorer, за да се появи превключвателят, а когато Windows откаже — показва отговора на Windows и какво да пробваш (рестарт, после SFC/DISM в „Поправка“)
- Проверката показва защо е спряла услуга — с думите на самия Windows

## 4.22.2 — 2026-11-08

### English
- Fixed: the language switcher by the clock (ENG/БЪЛ) gone because Windows 11's text input service stopped was not found — Check now finds it and its button starts the service again; languages are also counted from Windows 11's list
- Check blames a change only when it was made in the week before the trouble began; later trouble is told as new, not caused by the changes (no more "No Edge in the background" for a service that stopped two weeks later)

### Български
- Оправено: превключвателят за езика до часовника (ENG/БЪЛ), изчезнал заради спряла услуга за въвеждане на текст в Windows 11, не се намираше — сега Проверката я намира и бутонът ѝ я пуска отново; езиците се броят и от списъка на Windows 11
- Проверката обвинява промяна само ако е направена в седмицата преди проблема; по-късен проблем се показва като нов, не от промените (вече няма „Без Edge във фона“ за услуга, спряла две седмици по-късно)

## 4.22.1 — 2026-11-08

### English
- Check finds a missing language indicator by the clock (ENG/БЪЛ) — the input program not running, its sign-in task turned off or the language bar hidden — and brings it back with one click

### Български
- Проверката намира липсващ индикатор за езика до часовника (ENG/БЪЛ) — спряна програма за въвеждане, изключена задача при влизане или скрита лента за езика — и го връща с един клик

## 4.22.0 — 2026-11-07

### English
- Check fixes more by itself: removes a policy that stops Windows Update, cleans update blocks out of the hosts file (keeping a copy), makes a restore point, restarts the PC, and undoes all the likely changes of a problem at once
- Check tells whether Windows starts slower (or faster) since the changes
- A check in the background that finds something new says so with a notification by the clock; the menu shows the last count right from the start
- A Check button in the Tweaker, and after Debloat
- Fixed: a check cut off by an error stayed on "Checking…"; unreadable event logs were not mentioned; old crashes hid "no crashes from the changes"

### Български
- Проверката поправя повече сама: маха правило, което спира Windows Update, чисти блокировките на обновленията от hosts файла (със запазено копие), прави точка за възстановяване, рестартира компютъра и връща наведнъж всички вероятни виновници за даден проблем
- Проверката казва дали Windows тръгва по-бавно (или по-бързо) след промените
- Проверка във фона, която намери нещо ново, казва това с известие до часовника; менюто показва последния брой още от старта
- Бутон „Проверка“ в Tweaker и след Debloat
- Оправено: проверка, прекъсната от грешка, оставаше на „Проверявам…“; нечетими журнали не се споменаваха; стари сривове скриваха „няма сривове заради промените“

## 4.21.0 — 2026-11-06

### English
- **New Check page** — are the tweaks and Debloat changes working, and has anything gone wrong since?
  - Finds what Windows changed back (often after a big update), with Apply again
  - Checks the 40 services Windows needs (core, network, sound, protection, updates, Store, Start, search) and turns a disabled one back on with one click
  - Reads the event logs: crashes, freezes ("not responding"), blue screens, sudden shut-downs, graphics driver resets and failed services — and tells when they began after your changes, compared with as many days before them
  - Names the likely changes (the ones known to touch that part of Windows, newest first), each with Undo
  - Checks the desktop, the antivirus and its definitions, policies or a hosts file that block Windows Update, the internet and DNS, the page file, free space, a pending restart and a recent restore point
  - Catches risky mixes: telemetry off on an Insider build, Xbox apps removed with Game Pass games installed, printing off with printers installed
  - Checks by itself once a day; the menu shows a red count when something needs a look; the report can be copied
- **9 new tweaks**: Multi-Plane Overlay off (fixes flicker and stutter), no slowing of background programs, SysMain off, no 8.3 short names, Windows Update leaves drivers alone, Storage Sense, no suggestions when snapping, Alt+Tab without Edge tabs, This PC on the desktop
- **8 new Debloat options**: Chrome not kept running after closing, no Rewards and promotions in Edge (and Do Not Track), Firefox telemetry and studies off, PowerShell and .NET telemetry off, no feedback requests, no suggested actions when copying, no offline map downloads, pen workspace off

### Български
- **Нова страница „Проверка“** — работят ли туийковете и Debloat промените и счупило ли се е нещо след тях?
  - Намира какво е върнал Windows (често след голямо обновление), с бутон „Приложи отново“
  - Проверява 40-те услуги, които Windows използва (ядро, мрежа, звук, защита, обновления, Store, „Старт“, търсене), и включва изключена с един клик
  - Чете журналите: сривове, забивания („не отговаря“), сини екрани, внезапно изгасване, рестарт на драйвера на видеокартата и спрели услуги — и казва дали са започнали след промените ти, спрямо толкова дни преди тях
  - Показва вероятните виновници (промените, които засягат тази част от Windows, най-новите първо), всяка с „Върни“
  - Проверява работния плот, антивируса и дефинициите му, правила или hosts файл, които спират Windows Update, интернета и DNS, файла за виртуална памет, свободното място, чакащ рестарт и скорошна точка за възстановяване
  - Хваща рискови комбинации: изключена телеметрия на Insider версия, махнато Xbox приложение при инсталирани Game Pass игри, изключен печат при инсталирани принтери
  - Проверява сама веднъж на ден; менюто показва червено число, когато нещо иска внимание; отчетът може да се копира
- **9 нови туийка**: изключен Multi-Plane Overlay (маха трептенето и насичането), без забавяне на фоновите програми, изключен SysMain, без къси имена 8.3, Windows Update да не сменя драйверите, Storage Sense, без предложения при подреждане на прозорци, Alt+Tab без разделите на Edge, „Този компютър“ на работния плот
- **8 нови опции в Debloat**: Chrome да не остава пуснат след затваряне, без Rewards и реклами в Edge (и „Не ме следи“), без телеметрия и проучвания във Firefox, без телеметрия на PowerShell и .NET, без молби за обратна връзка, без предложения при копиране, без сваляне на офлайн карти, изключено работно място за писалка

## 4.20.0 — 2026-11-05

### English
- A tidier menu: the groups (Clean, Files, System, PC, Safety) have titles that open and close them; when the window is small, the group you are in and as many others as fit stay open, so the buttons stay big enough to read. A closed group shows a dot when something inside needs a look
- Search in Settings
- Clearer cleanup buttons: Clean everything and Only the selected

### Български
- По-подредено меню: групите (Почистване, Файлове, Система, Компютър, Сигурност) имат заглавия, с които се отварят и затварят; в малък прозорец остават отворени групата, в която си, и колкото още се побират, така че бутоните са достатъчно големи за четене. Затворена група показва точка, когато нещо вътре иска внимание
- Търсене в настройките
- По-ясни бутони за почистване: Почисти всичко и Само избраното

## 4.19.3 — 2026-11-01

### English
- Much lighter in the tray (processor about 13% → 1% of a core): at sign-in the drive scan, the junk count and the start page's checks wait until the window is opened or a few minutes pass
- Hidden, memory is read every 5 seconds instead of every second
- Smoother animations that stand still while the window is not in front

### Български
- Много по-лека в трея (процесор от около 13% на 1% от ядро): при влизане в Windows сканирането на диска, боклуците и проверките на началната страница чакат да отвориш прозореца или няколко минути
- Скрита, паметта се чете на 5 секунди вместо всяка секунда
- По-леки анимации, които спират, когато прозорецът не е отпред

## 4.19.2 — 2026-10-30

### English
- Fixed: since 4.19.0 the window stayed empty and dark (the page had grown past what WebView2 loads that way)
- Started in the tray, no empty window shows while it starts

### Български
- Оправено: от 4.19.0 прозорецът оставаше празен и тъмен (страницата беше станала по-голяма, отколкото WebView2 зарежда по този начин)
- Тръгнала в трея, вече не се показва празен прозорец, докато се зарежда

## 4.19.1 — 2026-10-30

### English
- Fixed: started hidden in the tray (with Windows or after an update), the app opened as an empty dark window
- New screenshots in the README

### Български
- Оправено: тръгнала скрита в трея (с Windows или след обновление), програмата се отваряше като празен тъмен прозорец
- Нови снимки в README

## 4.19.0 — 2026-10-30

### English
- New Debloat page: everything Win11Debloat (by Raphire) does, built into the app — 93 changes to Windows (telemetry, ads, Bing and Copilot, Recall, widgets, the taskbar, Start, File Explorer, Windows Update and more) and 162 apps to remove, with its recommended choice, presets and taking back
- 4 more of the app's own: no sponsored apps, no Store apps in the background, Edge not kept in memory, no Office telemetry
- Everything in Bulgarian, with what each change does

### Български
- Нова страница Debloat: всичко от Win11Debloat (на Raphire), вградено в програмата — 93 промени в Windows (телеметрия, реклами, Bing и Copilot, Recall, уиджети, лентата на задачите, Старт, File Explorer, Windows Update и още) и 162 приложения за премахване, с препоръчания избор, готови пакети и връщане
- Още 4 от програмата: без спонсорирани приложения, без Store приложения във фона, Edge да не стои в паметта, без телеметрия в Office
- Всичко е на български, с обяснение какво прави всяка промяна

## 4.18.0 — 2026-10-29

### English
- Home: modes — Balanced, Games, Saver set the power plan, background work and game mode in one click; cards for the Windows start, heat and the battery; how much the app has freed in all
- Processes: priority (now or remembered for the program), Efficiency mode and pause. Games are never touched, so no anti-cheat flags the app
- Game mode switches to the best performance power plan while you play and gives yours back after
- Memory: who uses it, and a warning when a program keeps growing (a leak)
- Duplicates: similar photos — resized, re-saved or edited copies, with pictures
- Startup: a program can start 30 s to 5 min after signing in, so the desktop is ready sooner
- Speed test: ping under load (bufferbloat), graded A to D with what helps
- Passwords: a strong password generator
- Settings: start hidden in the tray (by the clock) instead of the whole window
- Fixed: started with Windows, the app showed its whole window once the page had loaded instead of staying in the tray

### Български
- Начало: режими — Баланс, Игри, Пестене сменят захранването, фоновите задачи и game mode с едно натискане; карти за тръгването на Windows, температурата и батерията; колко е освободила програмата общо
- Процеси: приоритет (сега или запомнен за програмата), Efficiency mode и пауза. Игрите не се докосват, за да не засече програмата anti-cheat
- Game mode превключва на режим за най-добра производителност по време на игра и връща твоя след нея
- Памет: кой я използва и предупреждение, когато програма расте постоянно (изтичане)
- Дубликати: подобни снимки — смалени, презаписани или обработени копия, със снимки
- Стартиране: програма може да тръгва 30 s до 5 мин след влизането, за да е готов работният плот по-бързо
- Тест за скорост: пинг при натоварване (bufferbloat) с оценка от A до D и какво помага
- Пароли: генератор на силни пароли
- Настройки: тръгване скрита в трея (до часовника) вместо на цял прозорец
- Оправено: при старт с Windows програмата показваше целия прозорец, щом се зареди, вместо да остане в трея

## 4.17.0 — 2026-10-29

### English
- Startup: how long Windows takes to start and what slows it, with a button to turn an app off
- Windows' heavy background work waits while you use the PC or play (Settings)
- Heat and speed: tells when the processor slows itself down, why, and what helps
- Battery: cycles, usage now, time left, wear and Windows' battery report
- Disks: a warning when an SSD is nearly full; TRIM back on with one click
- Automatic cleaning can do full maintenance and tells the result
- Go back to any restore point with one click
- Fixed: duplicates in a folder with a short Windows name could not be deleted

### Български
- Стартиране: колко бързо тръгва Windows и кое го бави, с бутон за изключване
- Тежките фонови задачи на Windows изчакват, докато работиш или играеш (Настройки)
- Температура и скорост: казва кога процесорът се забавя, защо и какво помага
- Батерия: цикли, колко харчи, колко остава, износване и отчетът на Windows
- Дискове: предупреждение при почти пълно SSD; TRIM се включва с едно натискане
- Автоматичното чистене може да прави пълна поддръжка и казва резултата
- Връщане до всяка точка за възстановяване с едно натискане
- Оправено: дубликати в папка с кратко име на Windows не можеха да се изтрият

## 4.16.0 — 2026-10-29

### English
- When a game starts and game mode frees the memory, a small card shows over the game for a few seconds: how much was freed and that game mode is on. It never takes the focus from the game
- The app looks for a new version every 3 hours, also while it waits in the tray. When one is out you get a Windows notification; click it to see what's new and update

### Български
- Когато пуснеш игра и game mode освободи паметта, над играта за няколко секунди се показва малка карта: колко памет е освободена и че game mode е включен. Не взима фокуса от играта
- Програмата проверява за нова версия на всеки 3 часа, и докато е в трея. Щом излезе нова, получаваш нотификация от Windows; натисни я, за да видиш какво ново и да обновиш

## 4.15.3 — 2026-10-28

### English
- Game mode now notices every game it can, also one played in a window, one an anti-cheat protects (Call of Duty) and one in any folder (Battle.net, own launchers, D:\Games). The memory is freed for each one

### Български
- Game mode вече засича всяка игра: и в прозорец, и защитена от anti-cheat (Call of Duty), и в каквато и да е папка (Battle.net, собствени лаунчъри, D:\Games). Паметта се освобождава за всяка от тях

## 4.15.2 — 2026-10-27

### English
- Windows Defender quarantined the app because of how 4.15.1 started with Windows (a Startup shortcut that ran an elevated task, which looks like malware getting round UAC). That is gone: a plain sign-in task, like other tools that need administrator rights use, and only when you turn it on in Settings. After updating, turn Start with Windows on again if you want it

### Български
- Windows Defender слагаше програмата под карантина заради начина, по който 4.15.1 тръгваше с Windows (пряк път в Startup, който пуска задача с администраторски права — прилича на вирус, който заобикаля UAC). Това е махнато: обикновена задача при влизане, както правят други програми с администраторски права, и само ако я включиш от Настройки. След обновлението включи „Пускай с Windows“ пак, ако го искаш

## 4.15.1 — 2026-10-26

### English
- Start with Windows works on every PC: a shortcut in the Startup folder starts the app in the tray with no rights prompt, and it shows in Task Manager → Startup apps, where it can be turned off too
- If the taskbar is not ready yet right after sign-in, the tray icon is tried again instead of the window showing

### Български
- Пускането с Windows работи на всеки компютър: пряк път в папката Startup пуска програмата в трея без въпрос за права и се вижда в Task Manager → Автоматично стартиращи приложения, откъдето може и да се изключи
- Ако лентата на задачите още не е готова веднага след влизане, иконата в трея се опитва пак, вместо да се показва прозорецът

## 4.15.0 — 2026-10-25

### English
- Starts with Windows, hidden in the tray by the clock, with no rights prompt, so game mode and the memory cleaning keep working; closing the window hides it there (Exit is in the icon's menu). Settings → Start with Windows turns it off

### Български
- Тръгва с Windows, скрита в трея до часовника, без въпрос за права, за да работят режим „Игри“ и чистенето на паметта; затварянето на прозореца я скрива там („Изход“ е в менюто на иконката). Изключва се от Настройки → Пускай с Windows

## 4.14.0 — 2026-10-25

### English
- A report after every game: FPS, 1% low, load and temperature against the last time, and what held the game back
- Safer next to anti-cheats: game mode no longer opens the game's process at all — 3D is read from Windows' counters, and high priority is set by Windows itself from the game's next start
- Automatic memory cleaning no longer empties a running game's memory

### Български
- Отчет след всяка игра: FPS, 1% low, натоварване и температура спрямо миналия път и какво е спирало играта
- По-безопасно с анти-чийтовете: режим „Игри“ вече изобщо не отваря процеса на играта — 3D се чете от броячите на Windows, а високият приоритет се задава от самия Windows от следващото пускане
- Автоматичното чистене на паметта вече не изпразва паметта на пусната игра

## 4.13.0 — 2026-10-25

### English
- Game mode by itself no longer freezes launchers: launchers and updaters are never taken for the game or closed, a game must stay in front for 12 seconds first, and freeing memory clears only Windows' file cache, so no running program loses its memory
- Fixed the Save and Load buttons in Settings, and a new settings icon

### Български
- Режим „Игри“ вече не забива лаунчерите: лаунчерите и ъпдейтърите никога не се взимат за игра и не се затварят, играта трябва да е отпред 12 секунди, а освобождаването на паметта чисти само кеша на Windows, без да взима паметта на работещите програми
- Поправени бутоните „Запиши“ и „Зареди“ в Настройки и нова иконка за настройките

## 4.12.0 — 2026-10-25

### English
- A livelier Carbon look: a slow aurora behind the page, a light on the cards that follows the cursor, glowing titles, menu and progress bars

### Български
- По-жив вид Carbon: бавно сияние зад страницата, светлина по картите, която следва мишката, светещи заглавия, меню и ленти за напредък

## 4.11.0 — 2026-10-25

### English
- Viruses: when Windows Defender is gone or off, scan with ClamAV (free, open source), installed from the page; what it finds goes to quarantine
- Viruses: a check of the places malware hides in — startup programs, the hosts file and the proxy

### Български
- Вируси: когато Windows Defender липсва или е изключен, сканирай с ClamAV (безплатен, с отворен код), инсталира се от страницата; намереното отива под карантина
- Вируси: проверка на местата, където се крият вируси — програми при стартиране, файлът hosts и проксито

## 4.10.0 — 2026-10-25

### English
- New look, Carbon: near-black, big rounded cards, a lime accent and round icons in the menu
- Graphite and Ocean are still in Settings → Theme; an accent you picked yourself stays

### Български
- Нов вид Carbon: почти черно, големи заоблени карти, лайм зелен акцент и кръгли иконки в менюто
- Графит и Океан са в Настройки → Тема; акцент, който си избрал сам, остава

## 4.9.0 — 2026-10-25

### English
- Updates: pause Windows Update for 1–5 weeks, or take security updates only
- Passwords: lock a folder with a password (hidden and closed until unlocked here)
- Settings: move everything to another PC in one file — tweaks, your programs, settings
- Game mode: high priority for the game while you play

### Български
- Обновления: пауза на Windows Update за 1–5 седмици или само обновления за сигурност
- Пароли: заключи папка с парола (скрита и затворена, докато не я отключиш тук)
- Настройки: пренеси всичко на друг компютър с един файл — туийкове, програмите ти, настройки
- Режим „Игри“: висок приоритет на играта, докато играеш

## 4.8.0 — 2026-10-24

### English
- After an update, "What's new" lists every version you skipped, not only the last one
- A cleaner look: clearer focus, rows that light up under the mouse, softer cards
- Faster: the game watch no longer reads the settings file every 2 seconds

### Български
- След обновяване „Какво ново“ показва всички пропуснати версии, не само последната
- По-изчистен вид: по-ясен фокус, редове, които светват под мишката, по-меки карти
- По-бързо: следенето за игри вече не чете файла с настройките на всеки 2 секунди

## 4.7.0 — 2026-10-24

### English
- Game mode: an "Optimize for games" button — the Gaming tweaks (each one listed first and undoable), game mode that turns on by itself, and a clean shader cache, in one go
- Game mode: "Last games" — for every game played while game mode watched: how long, the highest processor and graphics load, the graphics card's highest temperature (NVIDIA) and memory use
- A junk reminder: when more than the chosen amount (2–20 GB, 5 by default) has piled up, the app says so with a Clean button — at most once every 3 days, also from the tray; it can be turned off in Settings
- Startup: a program that starts adding itself to Windows' startup is told at once (also from the tray) and marked in the menu
- Benchmark: where your processor and graphics card stand among all the ones in Tom's Hardware's game tests ("faster than 64% of 61 processors")

### Български
- Режим „Игри“: бутон „Оптимизирай за игри“ — туийковете за игри (всеки е показан преди това и може да се върне), сам включващ се режим „Игри“ и почистен кеш на шейдърите, наведнъж
- Режим „Игри“: „Последни игри“ — за всяка игра, докато режимът следи: колко е продължила, най-високото натоварване на процесора и видеокартата, най-високата температура на видеокартата (NVIDIA) и паметта
- Напомняне за боклуци: когато се съберат повече от избраното (2–20 GB, по подразбиране 5), програмата казва с бутон „Почисти“ — най-много веднъж на 3 дни, и от трея; изключва се от Настройки
- Стартиране: програма, която се добави към стартирането на Windows, се съобщава веднага (и от трея) и се отбелязва в менюто
- Бенчмарк: къде са твоят процесор и видеокарта сред всички в тестовете на Tom's Hardware в игри („по-бърз от 64% от 61 процесора“)

## 4.6.0 — 2026-10-24

### English
- Easy and Full view: the first start asks which one you want; Easy shows only the six main sections (PC health, Cleanup, Game mode, Programs, Updates, Viruses) with bigger buttons and the one-button cleanup, Full is everything as before
- A switch next to search changes the view at any time (also in Settings); the other sections are still found with search (Ctrl+K)

### Български
- Лесен и пълен изглед: при първо пускане програмата пита кой искаш; лесният показва само шестте основни раздела (Здраве на PC, Почистване, Режим „Игри“, Програми, Обновления, Вируси) с по-големи бутони и почистване с един бутон, а пълният е всичко както досега
- Ключ до търсенето сменя изгледа по всяко време (и от Настройки); другите раздели се намират с търсенето (Ctrl+K)

## 4.5.0 — 2026-10-24

### English
- New "Viruses" page: a quick, full or folder scan with Windows Defender's own engine (its database is updated every day); what it finds is listed with its files, and anything still active can be removed with one button; when another antivirus has replaced Defender, the page names it
- Network: ping to the servers of Counter-Strike 2 (Valve's live relay list), Fortnite and League of Legends, region by region, with the best one marked (Riot publishes no addresses for Valorant, so it is not included)
- Disk Analyzer: a "What can I delete?" button — junk and cache, old installers and archives in Downloads, disk images, big videos and the hibernation file, biggest first; nothing is deleted before you see the list and confirm
- Disk Analyzer: programs' own folders in Program Files and ProgramData can now be deleted (to the Recycle Bin), with a hint to uninstall them properly instead; Windows' own folders stay locked, and the lock now says why

### Български
- Нов раздел „Вируси“: бързо, пълно или сканиране на папка с двигателя на Windows Defender (базата му се обновява всеки ден); намереното е в списък с файловете, а останалото активно се премахва с един бутон; ако друга антивирусна програма е заменила Defender, разделът казва коя
- Мрежа: пинг до сървърите на Counter-Strike 2 (живият списък на Valve), Fortnite и League of Legends по региони, с отбелязан най-добрия (Riot не публикува адреси за Valorant, затова го няма)
- Анализ на диска: бутон „Какво да изтрия?“ — боклуци и кеш, стари инсталатори и архиви в Downloads, дискови образи, големи видеа и файлът за хибернация, най-големите първо; нищо не се трие, преди да видиш списъка и да потвърдиш
- Анализ на диска: папките на програмите в Program Files и ProgramData вече може да се трият (в кошчето), с подсказка да ги деинсталираш правилно; папките на Windows остават заключени, а катинарът казва защо

## 4.4.0 — 2026-10-20

### English
- Game mode: "Turn on by itself when a game starts" — any game is noticed as soon as its window comes to the front (games Windows knows, games from Steam, Epic, GOG, EA, Ubisoft, Xbox, Riot and others, and any full-screen program that draws in 3D); game mode turns on and, after the game, off again
- Game mode: while it is on, memory is freed the moment a game starts and again after you close it ("Free memory" switch)
- Game mode never closes the game's own launcher (Steam, Epic…), even when it is on the list, so the game keeps running

### Български
- Режим „Игри“: „Включвай сам при пускане на игра“ — всяка игра се засича, щом прозорецът ѝ излезе отпред (игрите, които Windows познава, игрите от Steam, Epic, GOG, EA, Ubisoft, Xbox, Riot и други, и всяка програма на цял екран с 3D графика); режимът се включва, а след играта се изключва
- Режим „Игри“: докато е включен, паметта се освобождава в момента, в който пуснеш игра, и отново след като я затвориш (ключът „Освободи паметта“)
- Режим „Игри“ никога не затваря лаунчера на играта (Steam, Epic…), дори да е в списъка, за да не спре и играта

## 4.3.0 — 2026-10-20

### English
- Programs: new "Install" tab — tick the programs you want (browsers, chat, game launchers, media, tools, hardware utilities) and install them all with one button, quietly, through winget (like Ninite); the ones you already have are marked
- New "Passwords" page: check whether a password has leaked (Have I Been Pwned — only the first 5 characters of its SHA-1 hash leave the PC), and see the passwords of saved Wi-Fi networks, hidden until you press the eye
- New "Blue screens" page: the last crashes and sudden power-offs from the Windows event log, explained in plain words (driver, graphics card, memory, hardware, drive, Windows files, sleep) with what helps and a button to the right place — including Windows' own memory test
- New "Recover files" page: find deleted photos, documents, videos, music or archives with Microsoft's Windows File Recovery, installed and driven from the app; what is found is saved to another drive
- Game mode: a frame counter — frames per second, 1% low and frame time of the game, and a small box above the game; counting is done by Intel's PresentMon (downloaded on request and checked by SHA-256), nothing is injected into the game
- Repair: a new quick fix for games that stutter after a driver update (clears the shader cache only)

### Български
- Програми: нов раздел „Инсталирай“ — отметни програмите, които искаш (браузъри, разговори, лаунчери за игри, музика и видео, полезни програми, за хардуера) и ги инсталирай всичките с един бутон, тихо, през winget (като Ninite); вече инсталираните са отбелязани
- Нов раздел „Пароли“: провери дали парола е изтичала (Have I Been Pwned — от компютъра излизат само първите 5 знака на SHA-1 хеша ѝ) и виж паролите на запазените Wi-Fi мрежи, скрити, докато не натиснеш окото
- Нов раздел „Сини екрани“: последните сривове и внезапни изключвания от журнала на Windows, обяснени на прост език (драйвер, видеокарта, памет, хардуер, диск, файлове на Windows, заспиване), с какво помага и бутон към правилното място — включително тестът на паметта на Windows
- Нов раздел „Изтрити файлове“: търси изтрити снимки, документи, видеа, музика или архиви с Windows File Recovery на Microsoft, инсталиран и управляван от програмата; намереното се запазва на друг диск
- Режим „Игри“: брояч на кадри — кадри в секунда, 1% low и време за кадър на играта, и малко прозорче над играта; брои PresentMon на Intel (свален при поискване и проверен по SHA-256), нищо не се вкарва в играта
- Поправка: нова бърза поправка за игри, които засичат след нов драйвер (изтрива само кеша на шейдърите)

## 4.2.1 — 2026-10-20

### English
- Benchmark: the bottleneck check now uses published test data (Tom's Hardware's GPU and CPU benchmark hierarchies: average frames per second over many games) instead of the app's own points, which wrongly reported a bottleneck for pairs like a Ryzen 5 2600 with a GTX 1660 Super
- Benchmark: the verdict is given for 1080p, 1440p and 4K, with your screen's resolution marked, and says how many frames per second the processor and the graphics card can each deliver
- Benchmark: for a processor or graphics card with no published tests (laptop chips, integrated graphics) no bottleneck verdict is given instead of a guess

### Български
- Бенчмарк: проверката за ботълнек вече ползва публикувани тестове (йерархиите на видеокарти и процесори на Tom's Hardware — средни кадри в секунда от много игри) вместо собствените точки на програмата, които грешно показваха ботълнек за двойки като Ryzen 5 2600 с GTX 1660 Super
- Бенчмарк: изводът е за 1080p, 1440p и 4K, като резолюцията на твоя екран е отбелязана, и показва колко кадъра в секунда може да даде процесорът и колко видеокартата
- Бенчмарк: за процесор или видеокарта без публикувани тестове (лаптоп чипове, вградена графика) не се дава извод за ботълнек вместо догадка

## 4.2.0 — 2026-10-20

### English
- Benchmark: a clear headline after the test — "No bottleneck — everything is fine", or which part is stronger (the processor or the graphics card) and by how much
- Benchmark: "What to do" — real steps, worst first, with a button to the right place (Processes, Clean, drive health, Windows graphics settings, Game mode, run the long test)
- Benchmark: more exact results — a short warm-up so the processor reaches its boost clock, one core is the best of three runs, and the app runs a little ahead of other programs while measuring
- Clean: one switch for a simple view — three totals (Windows, browsers, programs and games), what is safe, and one button; "Detailed" is the full list as before
- PC health: a new Speed card with the last benchmark, its bottleneck verdict and what it found

### Български
- Бенчмарк: ясен извод след теста — „Няма ботълнек — всичко е наред“ или коя част е по-силна (процесорът или видеокартата) и с колко
- Бенчмарк: „Какво да направиш“ — истински стъпки, най-важните първо, с бутон към правилното място (Процеси, Почистване, здраве на диска, настройки за графика на Windows, Режим Игри, дълъг тест)
- Бенчмарк: по-точни резултати — кратко загряване, за да стигне процесорът турбо честотата, едно ядро е най-доброто от три измервания, а програмата работи малко пред другите, докато мери
- Почистване: един бутон за лесен изглед — три суми (Windows, браузъри, програми и игри), какво е безопасно и един бутон; „Подробно“ е пълният списък както досега
- Здраве на PC: нова карта „Скорост“ с последния бенчмарк, извода за ботълнек и какво е намерил

## 4.1.0 — 2026-10-19

### English
- Benchmark: new graphics card test (a heavy WebGL 2 scene at 2560×1440, off screen) with the card's load, clocks, temperature, power and PCIe link read while it runs
- Benchmark: after the test, an analysis says for each part whether its values are normal and what to do when not (memory below its rating — turn on XMP/EXPO, one memory stick, an NVMe drive running like SATA, a graphics card slowing from heat or on a slower PCIe link, the test running on integrated graphics, other programs loading the processor)
- Benchmark: bottleneck check — whether the processor can keep the graphics card busy in games, with a balance bar
- Benchmark: "Long test" — 30 seconds of load that shows whether the speed drops from heat, with a chart
- The PC report also shows the graphics score and the bottleneck verdict

### Български
- Бенчмарк: нов тест на видеокартата (тежка WebGL 2 сцена в 2560×1440, извън екрана), като докато върви се четат натоварването, честотите, температурата, мощността и PCIe връзката на картата
- Бенчмарк: след теста анализът казва за всяка част дали стойностите са нормални и какво да направиш, ако не са (паметта е под номиналната си скорост — включи XMP/EXPO, само една плочка памет, NVMe диск, който работи като SATA, видеокарта, която се забавя от топлина или е на по-бавна PCIe връзка, тест на вградената графика, натоварен от други програми процесор)
- Бенчмарк: проверка за ботълнек — дали процесорът може да държи видеокартата заета в игрите, с лента за баланса
- Бенчмарк: „Дълъг тест“ — 30 секунди натоварване, които показват дали скоростта пада от топлина, с графика
- Докладът за компютъра показва и точките на видеокартата и дали има ботълнек

## 4.0.0 — 2026-10-19

### English
- New "Benchmark" page: processor (one core and all cores), memory (speed and latency) and a drive (sequential and 4K), in points, with the change since last time and a history
- New "Browser extensions" page: every extension in Chrome, Edge, Brave, Vivaldi, Opera and Firefox with what it may do, risky ones marked; it only reads, and "Open in browser" opens the browser's own page for it
- New PC report: one click on System information saves an HTML report on the Desktop (system, security, drives and their health, free space, network, startup programs, extensions, last benchmark) with what is worth a look
- New internet speed test on the Network page: download, upload, ping and jitter
- Search (Ctrl+K) can start the report, the benchmark and the speed test

### Български
- Нов раздел „Бенчмарк“: процесор (едно и всички ядра), памет (скорост и закъснение) и диск (последователно и 4K) — в точки, с промяната спрямо миналия път и история
- Нов раздел „Разширения на браузъра“: всички разширения в Chrome, Edge, Brave, Vivaldi, Opera и Firefox и какво им е позволено, рисковите са маркирани; само чете, а „Отвори в браузъра“ отваря страницата на самия браузър
- Нов доклад за компютъра: с едно натискане в „Информация“ записва HTML доклад на работния плот (система, защита, дискове и здравето им, свободно място, мрежа, програми при стартиране, разширения, последен бенчмарк) с нещата за проверка
- Нов тест на скоростта на интернета в „Мрежа“: сваляне, качване, пинг и колебание
- Търсенето (Ctrl+K) може да пуска доклада, бенчмарка и теста на скоростта

## 3.9.1 — 2026-10-19

### English
- Merge connections: on Windows older than 10 it now says plainly that net-merge needs Windows 10 or 11, instead of failing with "not a valid Win32 application"
- Merge connections: when net-merge cannot start, the reason is shown, and a "Reinstall net-merge" option is there
- The live network speed on the dashboard works on older Windows too (it was failing there with a "GetIfEntry2Ex" error)

### Български
- Обединяване на мрежи: на Windows по-стар от 10 вече казва ясно, че net-merge иска Windows 10 или 11, вместо грешка „not a valid Win32 application“
- Обединяване на мрежи: когато net-merge не може да стартира, се показва защо, и има „Инсталирай net-merge наново“
- Скоростта на мрежата на началния екран работи и на по-стар Windows (там даваше грешка „GetIfEntry2Ex“)

## 3.9.0 — 2026-10-18

### English
- Merge connections: each network shows its share of new connections and its measured speed
- Merge connections: when one network gets few connections (net-merge measured it much slower), the page says why
- Merge connections: new "Evenly" sharing choice, so a phone gets the same number of connections as the cable (restarts net-merge with the setting)
- Game mode never offers to close net-merge (closing it would cut the connections)

### Български
- Обединяване на мрежи: всяка мрежа показва какъв дял от новите връзки получава и до каква скорост е мерена
- Обединяване на мрежи: когато една мрежа получава малко връзки (net-merge я е измерил много по-бавна), страницата обяснява защо
- Обединяване на мрежи: нов избор „Поравно“, така телефонът получава толкова връзки, колкото и кабелът (рестартира net-merge с настройката)
- Режимът за игри никога не предлага да затвори net-merge (това би прекъснало връзките)

## 3.8.0 — 2026-10-18

### English
- Merge connections: "Download net-merge" now downloads it from the latest release and unpacks it into the app's own folder, so it is installed and found with one click (no going to the website); "download it from the site yourself" stays as an option

### Български
- Обединяване на мрежи: „Свали net-merge“ вече го сваля от последната версия и го разархивира в папката на програмата, така че се инсталира и намира с едно натискане (без ходене до сайта); „свали го ръчно от сайта“ остава като опция

## 3.7.0 — 2026-10-18

### English
- New "Merge connections" page: use several internet connections at once for more speed, through net-merge (a separate open-source tool — it detects, controls and shows live speeds; it is not bundled)
- Help for the Windows Defender false positive, where installing a network tool may trigger it: it explains the `!ml` detection, shows the exe's SHA-256, and has buttons that OPEN Windows Security and Microsoft's report page — the app never turns Defender off or adds an exclusion itself
- README: what to do when Defender flags the exe

### Български
- Нов раздел „Обединяване на мрежи“: използвай няколко връзки наведнъж за повече скорост, чрез net-merge (отделна програма с отворен код — засича я, управлява я и показва скоростта на живо; не е вградена)
- Помощ при фалшива тревога на Windows Defender, където инсталирането на мрежов инструмент може да я задейства: обяснява `!ml` детекцията, показва SHA-256 на файла и има бутони, които ОТВАРЯТ Windows Security и страницата за доклад на Microsoft — програмата никога не изключва Defender и не добавя изключение сама
- README: какво да направиш, когато Defender маркира файла

## 3.6.0 — 2026-10-18

### English
- New opening: the logo fills with liquid as the app loads, then flies into the title bar while the app opens out of it
- The "What's new" window and the update check wait until the opening has finished

### Български
- Ново отваряне на програмата: логото се пълни с течност, докато програмата зарежда, после отлита в заглавната лента, а програмата се отваря от него
- Прозорецът „Какво ново“ и проверката за нова версия изчакват отварянето да свърши

## 3.5.0 — 2026-10-18

### English
- New loading screen: an orbital ring and a bar that follow the real scan, with a percent
- Only the app's newest 3 restore points are kept; Windows' and drivers' points are never touched (can be turned off in Settings)
- Updates: a Shut down button next to Restart after installing
- Connection check: under 1 ms now shows as "<1 ms"
- Faster: the Memory and Processes pages do less work while the window is minimized
- Removed unused styles; the page is smaller

### Български
- Нов екран при зареждане: орбитален пръстен и лента, които следват истинското сканиране, с процент
- Пазят се само последните 3 точки за възстановяване на програмата; точките на Windows и драйверите не се пипат (изключва се от Настройки)
- Обновления: бутон „Изключи“ до „Рестартирай“ след инсталиране
- Проверка на връзката: под 1 ms вече се показва като „<1 ms“
- По-бързо: разделите „Памет“ и „Процеси“ работят по-малко, докато прозорецът е минимизиран
- Премахнати неизползвани стилове; страницата е по-малка

## 3.4.0 — 2026-10-18

### English
- Updates: a "Select all" button for each category (Windows, drivers)
- Added Quick fixes on the Repair page: restart Explorer, fix icons, reset the Store, reset Winsock
- Added a connection check on the Network page: ping, jitter and lost packets
- Added "Copy list" on the Programs page
- 7 new speed tweaks in the Tweaker
- The Repair page scrolls in a small window

### Български
- Обновления: бутон „Избери всички“ за всяка категория (Windows, драйвери)
- Добавени „Бързи поправки“ в раздел „Поправка“: рестарт на Explorer, поправка на иконите, нулиране на Store и на Winsock
- Добавена проверка на връзката в раздел „Мрежа“: ping, колебание и изгубени пакети
- Добавено „Копирай списъка“ в раздел „Програми“
- 7 нови tweak-а за производителност в Tweaker
- Раздел „Поправка“ вече се скролва в малък прозорец

## 3.3.0 — 2026-10-18

### English
- Added the Updates page: search and install Windows and driver updates
- Longer, smoother loading animation
- Animations across the app: pages, cards, buttons and the menu
- Keeping a new refresh rate is now asked in a notification on top
- Removed the Right-click menu page; entries it hid can be shown again in the Restore Center
- "Do it all" no longer suggests updating programs
- Fixed: NVIDIA's driver list said "no drivers for this card"

### Български
- Добавен раздел „Обновления“: търсене и инсталиране на обновления за Windows и драйвери
- По-дълга и по-плавна анимация при зареждане
- Анимации в цялата програма: страници, карти, бутони и менюто
- Запазването на нова честота на опресняване се пита с известие най-отгоре
- Премахнат раздел „Контекстно меню“; скритите от него записи се връщат от Центъра за възстановяване
- „Направи всичко“ вече не предлага обновяване на програми
- Поправено: списъкът с драйвери на NVIDIA казваше „няма драйвери за тази карта“

## 3.2.0 — 2026-10-18

### English
- New logo — in the app, on its icon and while it loads
- New loading animation in the Graphite colours
- Added the Graphics card page: live sensors, checks and details
- Added going back to an older graphics driver: one on the PC, or a recent one from NVIDIA
- Added removing the graphics driver like DDU, with a copy to put it back
- Added a check and a one-click fix for screens below their refresh rate
- Cloudflare is now the recommended DNS; Quad9 was removed
- Fixed Windows' white scrollbars in the Disk Analyzer and other lists
- The credits page in the new look

### Български
- Ново лого — в програмата, на иконата и при зареждане
- Нова анимация при зареждане в цветовете на Графит
- Добавен раздел „Видеокарта“: сензори на живо, проверки и подробности
- Добавено връщане към по-стар драйвер на видеокартата — от компютъра или от NVIDIA
- Добавено премахване на драйвера на видеокартата като DDU, с копие за връщане
- Добавена проверка и поправка с един клик за екрани под максималната им честота
- Cloudflare е препоръчаният DNS; Quad9 е премахнат
- Поправени белите плъзгачи на Windows в „Анализ на диска“ и други списъци
- Страницата „За програмата“ в новия вид

## 3.1.0 — 2026-10-17

### English
- New look: the Graphite theme, the Inter font and an emerald accent
- PC health is now a dashboard with live processor, graphics card, memory, drive and network
- Added the graphics card's temperature, load and video memory (NVIDIA; load for other cards)
- Added quick settings, help and presets cards on PC health
- Added a theme choice in Settings: Graphite or the old Ocean
- The 3.0 tweaks stay marked New until a version brings new ones

### Български
- Нов вид: тема Графит, шрифт Inter и изумруден акцент
- „Здраве на компютъра“ вече е табло с процесор, видеокарта, памет, диск и мрежа на живо
- Добавени температура, натоварване и видео памет на видеокартата (NVIDIA; натоварване за другите)
- Добавени бързи настройки, помощ и пресети в „Здраве на компютъра“
- Добавен избор на тема в Настройки: Графит или старият Океан
- Туийковете от 3.0 остават отбелязани като нови, докато някоя версия не добави нови

## 3.0.1 — 2026-10-17

### English
- Added presets in the Tweaker: Essential, Gaming, Privacy and Ultimate
- Fixed the motherboard shown twice in System info on self-built PCs

### Български
- Добавени пресети в Tweaker: Основен, Игри, Поверителност и Максимален
- Поправено: дънната платка се показваше два пъти в „Информация“ при сглобени компютри

## 3.0.0 — 2026-10-17

### English
- Added System info: processor, graphics, memory, motherboard, drives, monitors, security and battery, with tips
- Added Network: switch the DNS server after a speed test, and flush the DNS cache
- Added the right-click menu: hide entries that programs added, and show them again
- Added automatic cleaning on a schedule (Settings)
- Added 18 tweaks; new tweaks are shown first and marked New
- Added a Windows notification when a long job ends while the app is in the tray
- Added a line about the PC on PC health

### Български
- Добавена информация за системата: процесор, видеокарта, памет, дънна платка, дискове, монитори, защита и батерия, със съвети
- Добавена Мрежа: смяна на DNS сървъра след тест на скоростта и изчистване на DNS кеша
- Добавено контекстно меню: скриване на записите, които програмите са добавили, и връщането им
- Добавено автоматично почистване по график (Настройки)
- Добавени 18 туийка; новите излизат най-отгоре с надпис „Ново“
- Добавено известие от Windows, когато дълга задача приключи, докато програмата е в трея
- Добавен ред за компютъра в „Здраве на PC“

## 2.10.0 — 2026-10-16

### English
- Added optimization for HDDs (defragmentation with progress and Stop), not only TRIM for SSDs
- Added an analysis of how fragmented an HDD is
- Added the details of each disk: S.M.A.R.T. counters by name, Windows' log of disk errors and what can help
- Added a read-only check and a bad sector check (chkdsk /r) of a drive from its details
- Removed Epic Games and other launchers that update themselves from program updates
- Added a clear message when an update removes the program instead of updating it

### Български
- Добавена оптимизация и за HDD дисковете (дефрагментация с прогрес и „Спри“), не само TRIM за SSD
- Добавен анализ колко е фрагментиран един HDD
- Добавени подробности за всеки диск: S.M.A.R.T. показателите с имена, грешките на диска в дневника на Windows и какво може да помогне
- Добавени проверка само за четене и проверка за лоши сектори (chkdsk /r) на диск от подробностите му
- Махнати Epic Games и другите лаунчери, които се обновяват сами, от обновяването на програми
- Добавено ясно съобщение, когато обновяване премахне програмата, вместо да я обнови

## 2.9.1 — 2026-10-16

### English
- Fixed shortcuts that Windows still opens (the program was moved) being listed as broken: Windows itself is asked now

### Български
- Поправено: преки пътища, които Windows още отваря (програмата е преместена), се показваха като счупени — вече се пита самият Windows

## 2.9.0 — 2026-10-16

### English
- Added a new logo
- Added the app's own title bar with a button that hides the app in the tray, next to the clock
- Added a setting to use Windows' title bar instead
- Fixed the app opening behind other windows (e.g. the browser)
- Fixed starting the app again not bringing the open one to the front (also from the tray)
- Fixed tweak categories counting tweaks this Windows does not have
- Changed rows that scroll sideways to fade out where there is more
- Changed the README to a short one

### Български
- Добавено ново лого
- Добавена собствена заглавна лента с бутон, който скрива програмата в трея до часовника
- Добавена настройка за заглавната лента на Windows
- Поправено: програмата се отваряше зад други прозорци (напр. браузъра)
- Поправено: второ пускане не изкарваше отворената програма отпред (и от трея)
- Поправено: категориите в Туийкъра броиха и туийкове, които този Windows няма
- Редовете, които се превъртат настрани, избледняват там, където има още
- README е кратък

## 2.8.1 — 2026-10-16

### English
- Fixed working shortcuts being listed as broken: every path a shortcut stores is checked, and the 32/64-bit Program Files twin
- Fixed game mode listing a program's helpers on their own (e.g. Steam Client WebHelper): they are counted with their program
- Added reading the NVMe health log for power-on hours and wear when Windows does not give them

### Български
- Поправено: работещи преки пътища се показваха като счупени — проверяват се всички пътища в прекия път и двойникът в 32/64-битовия Program Files
- Поправено: режим „Игри“ показваше помощните процеси на програма отделно (напр. Steam Client WebHelper) — вече се броят с програмата
- Добавено четене на дневника за здраве на NVMe дисковете за часовете работа и износването, когато Windows не ги дава

## 2.8.0 — 2026-10-16

### English
- Removed Large files (the Disk Analyzer lists the largest files)
- Added a scan of drive C: when the app starts, so the Disk Analyzer is ready (can be turned off in Settings)
- Fixed Microsoft Edge, Chrome and Brave not updating through winget: their own updater is used
- Fixed updates failing for programs that are open (e.g. OBS): they are closed first and started again after
- Added the reason, "Try again" and "Website" for updates winget cannot do (403, installed another way)
- Added 13 tweaks: no startup delay, fewer animations, game priority, no network throttling, no Start recommendations, no Settings suggestions, no transparency, no recent files, no "- Shortcut", compact view, faster folders, no automatic restart after updates, Edge not in the background
- Fixed game mode offering xKi4o Cleaner itself and setups running from Temp
- Fixed starting programs again after game mode when the app runs without administrator rights

### Български
- Премахнати „Големи файлове“ (Анализът на диска показва най-големите файлове)
- Добавено сканиране на диск C: при стартиране, за да е готов Анализът на диска (изключва се от Настройки)
- Поправено: Microsoft Edge, Chrome и Brave не се обновяваха през winget — ползва се техният собствен обновител
- Поправено: обновяването на отворени програми (напр. OBS) се проваляше — затварят се преди това и се пускат отново след него
- Добавени причина, „Опитай пак“ и „Сайт“ за обновления, които winget не може да направи (403, инсталирана по друг начин)
- Добавени 13 туийка: без забавяне при стартиране, по-малко анимации, приоритет за игрите, без ограничаване на мрежата, без препоръки в „Старт“, без предложения в Настройки, без прозрачност, без скорошни файлове, без „ - Пряк път“, компактен изглед, по-бързи папки, без автоматичен рестарт след ъпдейти, Edge не във фона
- Поправено: режим „Игри“ предлагаше самия xKi4o Cleaner и инсталатори, пуснати от Temp
- Поправено: пускането на програмите след режим „Игри“, когато програмата работи без администраторски права

## 2.7.0 — 2026-10-16

### English
- **PC health** is the new start page: a score with what lowers it (junk, memory, free space, disk health, restore points, errors in the log, program updates) and **"Do all recommended"** — the chosen steps go through the job queue. Program updates are never pre-ticked.
- **Programs — an uninstaller like Revo.** Every installed program with its size, install date and when it was last used. Uninstalling runs the program's own uninstaller and waits for it (and for whatever it starts), then looks for leftovers in three depths (safe, moderate, advanced): its folders in Program Files, ProgramData and AppData, shortcuts, registry keys. You review the list: certain ones are ticked, your settings and data are never pre-ticked. Files go to the Recycle Bin; registry keys are saved to a .reg file first and can be put back from the Restore Center. Windows keys, services and startup entries are never touched. Store apps can be removed too, and programs whose uninstaller is gone can be removed by force.
- **Program updates through winget:** the programs that have a newer version, updated one by one or all together, each with its own result.
- **Disk health (S.M.A.R.T.)** in Optimize: temperature, SSD wear, power-on time and errors, with a plain verdict. A disk in trouble is warned about a few seconds after the app starts.
- **Game mode:** one click closes the programs you chose and frees RAM; turning it off starts them again (without administrator rights). It never changes the power plan, services or Windows settings.
- **Empty folders and broken shortcuts:** finds empty folders (a folder holding only empty folders counts too) in your folders, and shortcuts on the desktop, in the Start menu and Quick Launch that point to nothing. Removed ones go to the Recycle Bin.

### Български
- **Здраве на компютъра** е новият начален екран: оценка и какво я сваля (боклуци, памет, свободно място, здраве на дисковете, точки за възстановяване, грешки в дневника, обновления на програми) и бутон **„Направи препоръчаното“** — избраните стъпки минават през опашката със задачи. Обновленията на програми никога не са отметнати предварително.
- **Програми — деинсталатор като Revo.** Всички инсталирани програми с размер, дата на инсталиране и кога са ползвани за последно. Деинсталирането пуска собствения деинсталатор на програмата и го изчаква (заедно с всичко, което той пусне), после търси остатъци на три нива (безопасно, умерено, разширено): папките ѝ в Program Files, ProgramData и AppData, преки пътища, ключове в регистъра. Ти преглеждаш списъка: сигурните са отметнати, твоите настройки и данни никога не са отметнати предварително. Файловете отиват в кошчето, а ключовете първо се записват в .reg файл и се връщат от Центъра за възстановяване. Ключове на Windows, услуги и стартиращи записи никога не се пипат. Премахват се и Store приложения, а програми без деинсталатор — принудително.
- **Обновяване на програмите през winget:** кои програми имат нова версия, обновяване една по една или всички наведнъж, всяка със свой резултат.
- **Здраве на дисковете (S.M.A.R.T.)** в „Оптимизация“: температура, износване на SSD, работни часове и грешки, с ясна оценка. За диск с проблем програмата предупреждава няколко секунди след стартиране.
- **Режим „Игри“:** с едно кликване затваря избраните от теб програми и освобождава RAM; при изключване ги пуска отново (без администраторски права). Никога не променя плана за захранване, услугите или настройките на Windows.
- **Празни папки и счупени преки пътища:** намира празни папки (и папки, в които има само празни папки) в твоите папки, и преки пътища на работния плот, в менюто „Старт“ и Quick Launch, които сочат към нищо. Премахнатите отиват в кошчето.

## 2.6.1 — 2026-10-15

### English
- **Updates from GitHub.** When the app starts it checks for a newer release. If there is one, it shows what is new and updates itself with one click — the new version is downloaded, checked (size, SHA-256, a real Windows program) and put in place, then the app restarts. The check can be turned off in Settings.
- **What's new.** After an update the app shows once what changed; the list is also in Settings.
- **Windows logs:** the update logs in `ProgramData\USOShared\Logs\System` belong to Windows alone and cannot be deleted even by an administrator. They are no longer counted and then refused on every cleaning.
- **Error reports:** "Latest problems elsewhere" shows only the last 3 days, each problem once (with how many times it happened).

### Български
- **Ъпдейти от GitHub.** При стартиране програмата проверява за нова версия. Ако има, показва какво е новото и се обновява с едно кликване — новата версия се изтегля, проверява (размер, SHA-256, истинска програма за Windows) и се слага на мястото на старата, после програмата се рестартира. Проверката може да се изключи от Настройки.
- **Какво е новото.** След ъпдейт програмата веднъж показва какво се е променило; списъкът е и в Настройки.
- **Логове на Windows:** логовете на ъпдейтите в `ProgramData\USOShared\Logs\System` са само на Windows и не могат да се изтрият дори от администратор. Вече не се броят и не се отказват при всяко почистване.
- **Доклади за грешки:** „Последни проблеми другаде“ показва само последните 3 дни, всеки проблем по веднъж (с броя пъти).

## 2.6.0 — 2026-10-15

### English
- **Fixed: cleaning did not start** after "Skip locked files" or "Close all" (two page functions had the same names as the app's bindings). The same bug kept **settings from being saved** — they are saved now.
- **Background jobs:** long jobs run one at a time while you use the other sections. A new one waits in a queue (a notice says after which job it starts), and a bar at the bottom shows what runs, its progress and what waits — open, stop or remove from there.
- **Disk Analyzer like TreeSize:** drives with % free, an expandable tree with size, % of the parent folder, files, folders and date, keyboard control, "Expand the largest", a side panel with details and a space map, the largest files and the space by kind and by extension.
- **Real icons** of programs and files in cleanup, processes, startup, the apps in the way, the Disk Analyzer, Large files, Duplicates and the Restore Center.
- **Apps in the way are closed by force** before cleaning (always works; the dialog says unsaved work is lost). Can be turned off in Settings.
- **Parts of Windows are never offered for closing** (anything from the Windows folder or made as part of Windows, e.g. CrossDeviceResume, ShellHost).
- **Restore Center:** a red button deletes all restore points (after a confirmation, optionally keeping the newest).

### Български
- **Поправено: почистването не тръгваше** след „Пропусни заключените файлове“ или „Затвори всички“ (две функции в интерфейса имаха същите имена като връзките към програмата). Същата грешка пречеше **настройките да се записват** — вече се записват.
- **Фонови задачи:** дългите задачи вървят една по една, докато използваш другите раздели. Новата чака на опашка (известие казва след коя започва), а лента отдолу показва какво работи, напредъка и какво чака — оттам се отваря, спира или маха.
- **Анализ на диска като TreeSize:** дисковете с процент свободно място, дърво с размер, % от горната папка, файлове, папки и дата, управление с клавиатурата, „Разгъни най-голямото“, страничен панел с подробности и карта на мястото, най-големите файлове и мястото по вид и по разширение.
- **Истински иконки** на програмите и файловете при почистване, процеси, стартиране, програмите, които пречат, анализа на диска, големите файлове, дубликатите и Центъра за възстановяване.
- **Програмите, които пречат, се затварят принудително** преди почистване (винаги работи; прозорецът казва, че незапазената работа се губи). Може да се изключи от Настройки.
- **Части от Windows никога не се предлагат за затваряне** (всичко от папката на Windows или направено като част от Windows — напр. CrossDeviceResume, ShellHost).
- **Център за възстановяване:** червен бутон изтрива всички точки за възстановяване (след потвърждение, по желание без най-новата).

## 2.5.0 — 2026-10-14

### English
- New sections: **Duplicates** (SHA-256 of the content, the last copy can never be deleted), **Large files**, **Processes**, **Restore Center** and **Logs & error reports** with "Copy report".
- A new sidebar, the command palette (Ctrl+K) and a live CPU/RAM readout.

### Български
- Нови раздели: **Дубликати** (SHA-256 на съдържанието, последното копие никога не може да се изтрие), **Големи файлове**, **Процеси**, **Център за възстановяване** и **Логове и доклади за грешки** с „Копирай доклад“.
- Ново странично меню, команден панел (Ctrl+K) и жив показател за CPU/RAM.
