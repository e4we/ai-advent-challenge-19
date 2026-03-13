package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
)

// ============================================================
// 1. Входные структуры для каждого MCP-инструмента
// ============================================================

// SearchInput — параметры инструмента search.
type SearchInput struct {
	Query string `json:"query"`
}

// SummarizeInput — параметры инструмента summarize.
type SummarizeInput struct {
	Text      string `json:"text"`
	MaxLength int    `json:"max_length"`
}

// SaveToFileInput — параметры инструмента save_to_file.
type SaveToFileInput struct {
	Filename string `json:"filename"`
	Content  string `json:"content"`
}

// ============================================================
// 2. Реализации инструментов (бизнес-логика)
// ============================================================

// toolSearch имитирует поиск данных по запросу.
// В реальном проекте здесь был бы вызов API поисковика, БД и т.д.
func toolSearch(query string) string {
	// Имитация результата поиска — в учебном проекте возвращаем
	// фиксированные данные, чтобы пайплайн можно было отладить.
	results := map[string]string{
		"golang": `Go (Golang) — компилируемый язык программирования, разработанный Google.
Отличается простотой синтаксиса, встроенной поддержкой конкурентности через горутины
и каналы, быстрой компиляцией и статической типизацией. Широко используется для
микросервисов, CLI-утилит, облачной инфраструктуры (Docker, Kubernetes написаны на Go).
Стандартная библиотека покрывает HTTP-серверы, криптографию, работу с JSON и многое другое.`,
		"mcp": `Model Context Protocol (MCP) — открытый протокол от Anthropic для интеграции
LLM-приложений с внешними источниками данных и инструментами. MCP определяет
клиент-серверную архитектуру: MCP-серверы предоставляют инструменты (tools), ресурсы
(resources) и промпты (prompts) через стандартизированный протокол. Поддерживает
транспорт через stdio и Streamable HTTP.`,
	}

	query = strings.ToLower(query)
	for key, val := range results {
		if strings.Contains(query, key) {
			return val
		}
	}
	return fmt.Sprintf("Результаты поиска по запросу '%s': информация не найдена в локальной базе.", query)
}

// toolSummarize «суммаризирует» текст — обрезает до maxLength символов.
// В реальном проекте можно было бы вызвать отдельный LLM-запрос.
func toolSummarize(text string, maxLength int) string {
	if maxLength <= 0 {
		maxLength = 200
	}
	// Убираем переносы для компактности
	compact := strings.Join(strings.Fields(text), " ")
	if len([]rune(compact)) > maxLength {
		runes := []rune(compact)
		return string(runes[:maxLength]) + "..."
	}
	return compact
}

// toolSaveToFile сохраняет контент в файл.
func toolSaveToFile(filename, content string) (string, error) {
	err := os.WriteFile(filename, []byte(content), 0644)
	if err != nil {
		return "", fmt.Errorf("ошибка записи в файл %s: %w", filename, err)
	}
	return fmt.Sprintf("Файл '%s' успешно сохранён (%d байт).", filename, len(content)), nil
}

// ============================================================
// 3. Определение инструментов для Claude
// ============================================================

func buildTools() []anthropic.ToolUnionParam {
	toolDefs := []anthropic.ToolParam{
		{
			Name:        "search",
			Description: anthropic.String("Ищет информацию по текстовому запросу. Возвращает найденный текст."),
			InputSchema: anthropic.ToolInputSchemaParam{
				Properties: map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Поисковый запрос",
					},
				},
				Required: []string{"query"},
			},
		},
		{
			Name:        "summarize",
			Description: anthropic.String("Суммаризирует (сокращает) переданный текст до указанной длины."),
			InputSchema: anthropic.ToolInputSchemaParam{
				Properties: map[string]any{
					"text": map[string]any{
						"type":        "string",
						"description": "Текст для суммаризации",
					},
					"max_length": map[string]any{
						"type":        "integer",
						"description": "Максимальная длина саммари в символах",
					},
				},
				Required: []string{"text"},
			},
		},
		{
			Name:        "save_to_file",
			Description: anthropic.String("Сохраняет текстовое содержимое в файл с указанным именем."),
			InputSchema: anthropic.ToolInputSchemaParam{
				Properties: map[string]any{
					"filename": map[string]any{
						"type":        "string",
						"description": "Имя файла для сохранения",
					},
					"content": map[string]any{
						"type":        "string",
						"description": "Содержимое для записи в файл",
					},
				},
				Required: []string{"filename", "content"},
			},
		},
	}

	tools := make([]anthropic.ToolUnionParam, len(toolDefs))
	for i, t := range toolDefs {
		t := t
		tools[i] = anthropic.ToolUnionParam{OfTool: &t}
	}
	return tools
}

// ============================================================
// 4. Диспетчер: выполняет вызов инструмента по имени
// ============================================================

func executeTool(name string, inputJSON json.RawMessage) (string, error) {
	switch name {
	case "search":
		var input SearchInput
		if err := json.Unmarshal(inputJSON, &input); err != nil {
			return "", fmt.Errorf("ошибка парсинга search input: %w", err)
		}
		fmt.Printf("  🔍 search(query=%q)\n", input.Query)
		result := toolSearch(input.Query)
		fmt.Printf("  ← результат: %d символов\n", len(result))
		return result, nil

	case "summarize":
		var input SummarizeInput
		if err := json.Unmarshal(inputJSON, &input); err != nil {
			return "", fmt.Errorf("ошибка парсинга summarize input: %w", err)
		}
		fmt.Printf("  📝 summarize(text_len=%d, max_length=%d)\n", len(input.Text), input.MaxLength)
		result := toolSummarize(input.Text, input.MaxLength)
		fmt.Printf("  ← результат: %d символов\n", len(result))
		return result, nil

	case "save_to_file":
		var input SaveToFileInput
		if err := json.Unmarshal(inputJSON, &input); err != nil {
			return "", fmt.Errorf("ошибка парсинга save_to_file input: %w", err)
		}
		fmt.Printf("  💾 save_to_file(filename=%q, content_len=%d)\n", input.Filename, len(input.Content))
		result, err := toolSaveToFile(input.Filename, input.Content)
		if err != nil {
			return "", err
		}
		fmt.Printf("  ← %s\n", result)
		return result, nil

	default:
		return "", fmt.Errorf("неизвестный инструмент: %s", name)
	}
}

// ============================================================
// 5. Агентный цикл: отправка → tool_use → результат → повтор
// ============================================================

func runPipeline(ctx context.Context, client anthropic.Client, userPrompt string) error {
	fmt.Println("═══════════════════════════════════════════════")
	fmt.Printf("👤 Пользователь: %s\n", userPrompt)
	fmt.Println("═══════════════════════════════════════════════")

	tools := buildTools()

	// Системный промпт направляет Claude выстраивать цепочку
	systemPrompt := `Ты — ассистент с доступом к трём инструментам: search, summarize, save_to_file.

Когда пользователь просит найти информацию, суммаризировать и сохранить —
выполняй это последовательной цепочкой:
1. Сначала вызови search для получения данных.
2. Затем вызови summarize, передав результат search.
3. Наконец, вызови save_to_file, передав результат summarize.

Вызывай инструменты по одному, дожидаясь результата каждого перед следующим вызовом.
После завершения всей цепочки сообщи пользователю итог.`

	messages := []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock(userPrompt)),
	}

	step := 0
	for {
		step++
		fmt.Printf("\n--- Шаг %d: запрос к Claude ---\n", step)

		resp, err := client.Messages.New(ctx, anthropic.MessageNewParams{
			Model:     anthropic.ModelClaudeHaiku4_5,
			MaxTokens: 4096,
			System: []anthropic.TextBlockParam{
				{Text: systemPrompt},
			},
			Messages: messages,
			Tools:    tools,
		})
		if err != nil {
			return fmt.Errorf("ошибка API на шаге %d: %w", step, err)
		}

		fmt.Printf("   stop_reason: %s\n", resp.StopReason)

		// Собираем tool_result блоки
		var toolResults []anthropic.ContentBlockParamUnion

		for _, block := range resp.Content {
			switch variant := block.AsAny().(type) {
			case anthropic.TextBlock:
				fmt.Printf("   💬 Claude: %s\n", variant.Text)

			case anthropic.ToolUseBlock:
				fmt.Printf("   🔧 Вызов инструмента: %s (id=%s)\n", variant.Name, variant.ID)

				inputJSON, _ := json.Marshal(variant.Input)
				result, execErr := executeTool(variant.Name, inputJSON)
				if execErr != nil {
					log.Printf("   ❌ Ошибка: %v", execErr)
					toolResults = append(toolResults,
						anthropic.NewToolResultBlock(variant.ID, fmt.Sprintf("Ошибка: %v", execErr), true),
					)
				} else {
					toolResults = append(toolResults,
						anthropic.NewToolResultBlock(variant.ID, result, false),
					)
				}
			}
		}

		// Добавляем ответ ассистента в историю через ToParam()
		messages = append(messages, resp.ToParam())

		// Если были tool_use — отправляем результаты и продолжаем цикл
		if len(toolResults) > 0 {
			messages = append(messages, anthropic.NewUserMessage(toolResults...))
			continue
		}

		// Если stop_reason == "end_turn" — цепочка завершена
		if resp.StopReason == "end_turn" {
			fmt.Println("\n═══════════════════════════════════════════════")
			fmt.Println("✅ Пайплайн завершён")
			fmt.Println("═══════════════════════════════════════════════")
			return nil
		}

		// Защита от бесконечного цикла
		if step > 15 {
			return fmt.Errorf("превышен лимит шагов (%d)", step)
		}
	}
}

// ============================================================
// 6. Точка входа
// ============================================================

func main() {
	// SDK автоматически берёт ключ из ANTHROPIC_API_KEY
	client := anthropic.NewClient()

	ctx := context.Background()

	// Запрос, который побуждает Claude использовать все три инструмента
	// в цепочке: search → summarize → save_to_file
	prompt := `Найди информацию про Golang, суммаризируй её до 500 символов
и сохрани результат в файл "golang_summary.md".`

	if err := runPipeline(ctx, client, prompt); err != nil {
		log.Fatalf("Ошибка пайплайна: %v", err)
	}

	// Проверяем, что файл действительно создан
	fmt.Println("\n--- Проверка результата ---")
	data, err := os.ReadFile("golang_summary.md")
	if err != nil {
		log.Fatalf("Файл не найден: %v", err)
	}
	fmt.Printf("📄 Содержимое golang_summary.md:\n%s\n", string(data))
}
