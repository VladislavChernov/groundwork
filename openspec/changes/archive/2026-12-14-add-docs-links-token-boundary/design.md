# Design: boundaries и ASCII case folding в `template-v1`

## Граница решения

Изменение добавляет две opt-in настройки detection в `syntax.pattern`. Каталоги,
resolution, finding/result JSON, counters и CLI остаются прежними. Каноническая
спецификация capability пока представлена действующими bundle
`add-docs-links`/`add-docs-links-cli`; этот документ является активной delta и
не заменяет их до архивирования.

## Объявление и валидация

### `boundary`

```json
"boundary": {
  "before": {"kind": "word", "chars": "-"},
  "after": {"kind": "word", "chars": "-"}
}
```

- отсутствующее поле, `{}`, отсутствующая сторона и `{}` стороны — no-op;
- `before`/`after` — объекты; разрешены только `kind` и `chars`;
- `kind` — optional строка `none|word`, default `none`;
- `word` добавляет ASCII `[A-Za-z0-9_]` к набору ограничивающих байтов;
- `chars` — optional строка с 0–32 уникальными printable ASCII bytes
  (`0x20`..`0x7e`), добавляемая к набору. При `kind:none` это единственный
  набор; пустая строка не добавляет символов;
- неизвестные ключи, null/wrong types, неизвестный kind, дубликаты,
  control/non-ASCII и >32 символов — `invalid_profile`.

Соседний byte, принадлежащий набору стороны, отклоняет весь regex match. Начало
и конец строки всегда удовлетворяют границе. Класс `word` ASCII-only; UTF-8
байты вне ASCII не принадлежат ему. Дефис не входит в `word` и добавляется только
явным `chars`. Фильтрация применяется после полного `FindAllStringIndex`, поэтому
отклонённый match не мешает последующему match на той же строке. `raw` остаётся
точно срезом полного match; extractor не меняется.

Поля `boundary` и его содержимое валидируются локально строго; глобальная
строгость всего `syntax` не включается, чтобы не менять обработку существующих
информационных полей.

### `case_folding`

Поле `case_folding` — optional строка `none|ascii`, default `none`; `null`,
нестроковые значения и неизвестное значение — `invalid_profile`. В `ascii`:

- ASCII-буква каждого литерала expression компилируется в ASCII-класс обоих
  вариантов регистра;
- `{slug}` использует `[A-Za-z0-9]+(?:-[A-Za-z0-9]+)*` вместо lower-only класса;
- прочие token grammar остаются прежними. Их алфавиты уже включают свои допустимые
  варианты регистра либо не содержат букв;
- непечатаемые/не-ASCII литералы не получают Unicode folding.

Нельзя lowercase весь source line или итоговый match: это испортило бы
`reference.raw` и captured value. Regex допускает варианты регистра, но возвращает
исходные байты. Catalog resolution продолжает получать сохранённый capture и
сравнивать его exact; case folding не меняет catalog semantics.

## Конвейер

`compileSyntax` декодирует новые fields, валидирует их до компиляции detector и
возвращает compiled boundary flags/chars и case-aware pattern. `detect` сохраняет
построчный обход и TrimSuffix(`\r`), получает `FindAllStringIndex`, применяет
before/after filter и добавляет неизменённый `line[start:end]`. Engine и resolver
не модифицируются. Отклонённые кандидаты не входят ни в один mode и counter.

## Совместимость и human gate

Defaults существуют только в compiled representation. Никакие значения не
добавляются к authored JSON, поэтому отсутствие новых полей сохраняет
family_binding и прежние результаты. Любое добавление/изменение поля остаётся в
authored syntax и меняет family binding. Без обновлённого approval это
`profile_approval_stale`; valid reapproval разрешает scan.

## Приёмочные примеры

- `REF-30XZ` при `after.kind: word` отклоняется; `REF-30.` и `REF-30` на конце
  строки принимаются;
- `XREF-30` отклоняется при `before.kind: word`, `(REF-30)` принимается с обеими
  сторонами;
- `chars: "-"` добавляет дефис. При `kind: word` он дополняет буквенно-цифровой
  класс, а при `kind: none` создаёт только custom class;
- отклонённый candidate перед валидным на строке не мешает его обнаружить;
- `ref-MiXeD` при `case_folding: ascii` сохраняет raw и value `MiXeD`; при
  каталоге `MiXeD` capture `mixed` не разрешается;
- boundary и folding работают для enabled, disabled и detection_only;
- malformed boundary/case_folding дают invalid_profile до source scan.

## Альтернативы

- Raw regex/lookaround отвергнуты: расширяют грамматику и зависят от regex dialect.
- Unicode case folding отвергнут: расширил бы semantics и сопоставление
  неоднозначных Unicode форм. Текущая настройка строго ASCII.
- Нормализация value перед lookup отвергнута: case folding — только detection,
  exact resolution остаётся отдельным обещанием.
- Включить boundary/folding по умолчанию отвергнуто: это меняло бы output и
  human approval у существующих profiles.
- Ограничить `chars` базовым `word` отвергнуто: при `kind:none` custom boundary
  остаётся выразимой без избыточной фиктивной настройки.
