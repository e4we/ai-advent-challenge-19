# MCP Tool Composition Pipeline

Учебный проект на Go — агентный цикл (agentic loop) с композицией трёх MCP-инструментов через Anthropic Claude API.

## Стек

- **Язык:** Go 1.23+
- **Зависимости:** `anthropic-sdk-go` v1.19.0
- **Модель:** Claude Haiku 4.5 (задана в коде как `anthropic.ModelClaudeHaiku4_5`)

## Структура

Монолит в одном файле `main.go`:

| Секция | Что делает |
|---|---|
| Входные структуры (`SearchInput`, `SummarizeInput`, `SaveToFileInput`) | Go-структуры для десериализации JSON-параметров инструментов |
| Бизнес-логика (`toolSearch`, `toolSummarize`, `toolSaveToFile`) | Реализации инструментов (search — заглушка с фиксированными данными, summarize — обрезка по длине, save_to_file — запись в файл) |
| `buildTools()` | Собирает массив `[]anthropic.ToolUnionParam` с JSON Schema как `map[string]any` |
| `executeTool(name, inputJSON)` | Диспетчер: роутит вызов по имени инструмента |
| `runPipeline(ctx, client, prompt)` | Агентный цикл: запрос -> tool_use -> executeTool -> tool_result -> повтор, до `end_turn` |
| `main()` | Создаёт клиент, запускает пайплайн, проверяет результат |

## Запуск

```bash
export ANTHROPIC_API_KEY="sk-ant-..."
go mod tidy
go run main.go
```

Требуется переменная окружения `ANTHROPIC_API_KEY`.

## Пайплайн

```
search("golang") -> summarize(результат, 150) -> save_to_file("golang_summary.md", результат)
```

Claude сам выстраивает цепочку на основе системного промпта. Результат каждого инструмента передаётся следующему через историю сообщений.

## Важные детали

- `toolSearch` — заглушка, возвращает фиксированные тексты по ключевым словам "golang" и "mcp"
- `toolSummarize` — простая обрезка по рунам, не LLM-суммаризация
- Защита от бесконечного цикла: максимум 15 шагов
- Файл `golang_summary.md` создаётся в текущей директории при запуске
- API: `resp.ToParam()` для добавления ответа в историю, `block.AsAny().(type)` для type switch по блокам
