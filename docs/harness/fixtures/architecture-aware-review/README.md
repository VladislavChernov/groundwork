# Fixture для architecture-aware review

Каталог содержит два документационных bundle для проверки нового checklist rule:

- `broken-bundle/` вводит новый слой, но не указывает architecture context;
- `unchanged-bundle/` явно указывает `Architecture context: unchanged`.

Эти fixtures — тестовый материал review gate, а не активные changes.
