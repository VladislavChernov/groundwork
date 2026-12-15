# Delta: новый слой аудита

## ADDED Requirements

### Requirement: audit-layer-boundary

Новый слой MUST иметь явную границу ответственности.

#### Scenario: Явная граница

**WHEN** layer запускается

**THEN** он MUST использовать объявленный dependency boundary.
