# Экраны

Номера экранов одни и те же в спеке, плане и на холсте. Холст —
[docs/design/screens/index.html](../design/screens/index.html), отдельные
макеты лежат рядом, снимки — в [png/](../design/screens/png/). Макеты задают
вид, поведение задаёт [спека](../spec.md), раздел «Правила экранов».

| №   | Экран                           | Маршрут                    | Макет                                                                 |
| --- | ------------------------------- | -------------------------- | --------------------------------------------------------------------- |
| 01  | Главная                         | `/`                        | [01-Main](../design/screens/01-Main.html)                             |
| 02  | Выбор категорий                 | `/choose`                  | [02-Categories](../design/screens/02-Categories.html)                 |
| 03  | Новое слово — лицо              | `/study/learn`             | [03-LearnFront](../design/screens/03-LearnFront.html)                 |
| 04  | Новое слово — открыто           | `/study/learn`             | [04-LearnRevealed](../design/screens/04-LearnRevealed.html)           |
| 05  | Повтор — обратное направление   | `/study/review`            | [05-ReviewReverse](../design/screens/05-ReviewReverse.html)           |
| 06  | Повтор — открыто                | `/study/review`            | [06-ReviewRevealed](../design/screens/06-ReviewRevealed.html)         |
| 07  | Действия с карточкой            | лист поверх 03–06          | [07-CardActions](../design/screens/07-CardActions.html)               |
| 08  | Словарь                         | `/vocabulary`              | [08-Vocabulary](../design/screens/08-Vocabulary.html)                 |
| 09  | Категория                       | `/vocabulary/:id`          | [09-Category](../design/screens/09-Category.html)                     |
| 10  | Новое слово (форма)             | `/words/new`               | [10-AddWord](../design/screens/10-AddWord.html)                       |
| 11  | Новая категория                 | лист                       | [11-AddCategory](../design/screens/11-AddCategory.html)               |
| 12  | Меню                            | `/menu`                    | [12-Menu](../design/screens/12-Menu.html)                             |
| 13  | Настройки                       | `/settings`                | [13-Settings](../design/screens/13-Settings.html)                     |
| 14  | Новое слово — уже есть          | `/words/new`               | [14-AddWordDuplicate](../design/screens/14-AddWordDuplicate.html)     |
| 15  | Дубликат — действия             | лист поверх 14             | [15-DuplicateActions](../design/screens/15-DuplicateActions.html)     |
| 16  | Поиск                           | `/search`                  | [16-Search](../design/screens/16-Search.html)                         |
| 17  | Поиск — пусто                   | `/search`                  | [17-SearchEmpty](../design/screens/17-SearchEmpty.html)               |
| 18  | Карточка слова — новое          | лист                       | [18-WordSheet](../design/screens/18-WordSheet.html)                   |
| 19  | Карточка слова — выучено        | лист                       | [19-WordSheetMastered](../design/screens/19-WordSheetMastered.html)   |
| 20  | Импорт — выбор файла            | `/import`                  | [20-ImportPick](../design/screens/20-ImportPick.html)                 |
| 21  | Импорт — предпросмотр           | `/import`                  | [21-ImportPreview](../design/screens/21-ImportPreview.html)           |
| 22  | Экспорт категории в CSV         | лист поверх 09, 27         | [22-CategoryExported](../design/screens/22-CategoryExported.html)     |
| 23  | Импорт — дубликаты и мёрж       | `/import`                  | [23-ImportMerge](../design/screens/23-ImportMerge.html)               |
| 24  | Вход                            | `/login` (рендерит сервер) | [24-Login](../design/screens/24-Login.html)                           |
| 25  | Цель на день выполнена          | `/study/*`                 | [25-SessionDone](../design/screens/25-SessionDone.html)               |
| 26  | Нечего повторять                | `/study/review`            | [26-ReviewEmpty](../design/screens/26-ReviewEmpty.html)               |
| 27  | Базовая / чужая общая категория | `/vocabulary/:id`          | [27-CategoryShared](../design/screens/27-CategoryShared.html)         |
| 28  | Редактирование слова            | `/words/:id/edit`          | [28-EditWord](../design/screens/28-EditWord.html)                     |
| 29  | Главная — офлайн                | `/`                        | [29-OfflineHome](../design/screens/29-OfflineHome.html)               |
| 30  | Словарь — офлайн                | `/vocabulary`              | [30-OfflineVocabulary](../design/screens/30-OfflineVocabulary.html)   |
| 31  | Главная — светлая               | `/`                        | [31-LightMain](../design/screens/31-LightMain.html)                   |
| 32  | Новое слово — светлая           | `/study/learn`             | [32-LightLearnRevealed](../design/screens/32-LightLearnRevealed.html) |
| 33  | Повтор обратный — светлая       | `/study/review`            | [33-LightReviewReverse](../design/screens/33-LightReviewReverse.html) |
| 34  | Действия с карточкой — светлая  | лист поверх 03–06          | [34-LightCardActions](../design/screens/34-LightCardActions.html)     |
| 35  | Словарь — светлая               | `/vocabulary`              | [35-LightVocabulary](../design/screens/35-LightVocabulary.html)       |
| 36  | Категория — светлая             | `/vocabulary/:id`          | [36-LightCategory](../design/screens/36-LightCategory.html)           |
| 37  | Поиск — светлая                 | `/search`                  | [37-LightSearch](../design/screens/37-LightSearch.html)               |
| 38  | Новое слово (форма) — светлая   | `/words/new`               | [38-LightAddWord](../design/screens/38-LightAddWord.html)             |
| 39  | Настройки — светлая             | `/settings`                | [39-LightSettings](../design/screens/39-LightSettings.html)           |
