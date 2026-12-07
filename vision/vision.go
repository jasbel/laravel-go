// Package vision reads the photo an administrator just took and suggests how to
// describe the product in it.
package vision

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"go.laravel.com/httpclient"
)

// Photo is an image stored for a product.
type Photo struct {
	Bytes []byte
	Mime  string
}

// Suggestion is what the model read in a photo. Any of its fields may be empty,
// so the capture screen offers them and the administrator decides.
type Suggestion struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Color       string `json:"color"`
	Category    string `json:"category"`
}

// Provider is what every vision model offers the capture screen.
type Provider interface {
	Describe(ctx context.Context, photo Photo, categories []string) (Suggestion, error)
}

// ZAI reads photos with one of Z.ai's GLM models, through their chat completions API.
type ZAI struct {
	Client *httpclient.Client
	Model  string
	// Effort is how much the model may reason before answering: "low", "high" or
	// "max". GLM always reasons, and "low" spends no reasoning tokens at all, which
	// is what an administrator waiting with the phone in their hand wants. An empty
	// effort leaves the choice to the model's own default.
	Effort string
}

const instructions = `Eres quien carga el inventario de una tienda de ropa en Bolivia.
Mira la prenda de la foto y responde SOLO con un objeto JSON con estas claves:
"name": nombre corto para la vitrina, máximo 60 caracteres, como "Camisa de lino blanca".
"description": dos o tres frases sobre tela, corte y cuándo usarla, en español, sin inventar precios ni marcas.
"color": el color principal en una palabra.
"category": la categoría de la lista que mejor calce, o "" si ninguna calza.
Categorías disponibles: %s.
No escribas nada fuera del JSON.`

func (z ZAI) Describe(ctx context.Context, photo Photo, categories []string) (Suggestion, error) {
	body := map[string]any{
		"model":       z.Model,
		"temperature": 0.2,
		"messages": []any{map[string]any{
			"role": "user",
			"content": []any{
				map[string]any{"type": "image_url", "image_url": map[string]string{"url": dataURI(photo)}},
				map[string]any{"type": "text", "text": fmt.Sprintf(instructions, strings.Join(categories, ", "))},
			},
		}},
	}
	if z.Effort != "" {
		body["reasoning_effort"] = z.Effort
	}

	answered, err := z.Client.JSON(body).PostJSON[completion](ctx, "/chat/completions")
	if err != nil {
		return Suggestion{}, fmt.Errorf("vision: asking %s about a photo: %w", z.Model, err)
	}
	if len(answered.Choices) == 0 {
		return Suggestion{}, fmt.Errorf("vision: %s answered nothing about the photo", z.Model)
	}

	return read(answered.Choices[0].Message.Content)
}

type completion struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func dataURI(photo Photo) string {
	mime := photo.Mime
	if mime == "" {
		mime = "image/jpeg"
	}

	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(photo.Bytes)
}

// read takes the JSON out of the model's answer, which often arrives wrapped in
// a code fence or a sentence...
func read(answer string) (Suggestion, error) {
	start := strings.Index(answer, "{")
	end := strings.LastIndex(answer, "}")
	if start == -1 || end < start {
		return Suggestion{}, fmt.Errorf("vision: the answer holds no JSON: %q", answer)
	}

	var suggestion Suggestion
	if err := json.Unmarshal([]byte(answer[start:end+1]), &suggestion); err != nil {
		return Suggestion{}, fmt.Errorf("vision: reading the answer %q: %w", answer, err)
	}

	suggestion.Name = strings.TrimSpace(suggestion.Name)
	suggestion.Description = strings.TrimSpace(suggestion.Description)
	suggestion.Color = strings.TrimSpace(suggestion.Color)
	suggestion.Category = strings.TrimSpace(suggestion.Category)

	return suggestion, nil
}
