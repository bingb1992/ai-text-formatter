package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"regexp"
	"strings"
)

type FormatRequest struct {
	Text string `json:"text"`
	Mode string `json:"mode"`
}

type FormatResponse struct {
	Result string `json:"result"`
}

func main() {
	http.HandleFunc("/", handleHome)
	http.HandleFunc("/api/format", handleFormat)

	log.Println("AI Text Formatter is running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("home").Parse(pageHTML))

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func handleFormat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req FormatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	result := formatText(req.Text, req.Mode)

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(FormatResponse{
		Result: result,
	})
}

func formatText(input string, mode string) string {
	text := strings.ReplaceAll(input, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.TrimSpace(text)

	if text == "" {
		return ""
	}

	lines := strings.Split(text, "\n")

	var cleanedLines []string
	blankCount := 0

	spaceRegex := regexp.MustCompile(`[ \t]+`)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		line = spaceRegex.ReplaceAllString(line, " ")

		if line == "" {
			blankCount++
			if blankCount <= 1 {
				cleanedLines = append(cleanedLines, "")
			}
			continue
		}

		blankCount = 0
		cleanedLines = append(cleanedLines, line)
	}

	result := strings.Join(cleanedLines, "\n")
	result = strings.TrimSpace(result)

	switch mode {
	case "single_line":
		result = regexp.MustCompile(`\s+`).ReplaceAllString(result, " ")
		result = strings.TrimSpace(result)

	case "paragraph":
		result = normalizeParagraphs(result)

	default:
		result = normalizeParagraphs(result)
	}

	return result
}

func normalizeParagraphs(text string) string {
	paragraphs := strings.Split(text, "\n\n")

	var normalized []string
	for _, paragraph := range paragraphs {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph == "" {
			continue
		}

		lines := strings.Split(paragraph, "\n")
		for i, line := range lines {
			lines[i] = strings.TrimSpace(line)
		}

		paragraph = strings.Join(lines, " ")
		paragraph = regexp.MustCompile(`[ \t]+`).ReplaceAllString(paragraph, " ")
		normalized = append(normalized, paragraph)
	}

	return strings.Join(normalized, "\n\n")
}

const pageHTML = `
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>AI Text Formatter</title>
  <style>
    body {
      font-family: Arial, sans-serif;
      max-width: 1100px;
      margin: 40px auto;
      padding: 0 20px;
      color: #222;
      line-height: 1.5;
    }

    h1 {
      margin-bottom: 8px;
    }

    .subtitle {
      color: #666;
      margin-bottom: 24px;
    }

    .toolbar {
      margin-bottom: 16px;
      display: flex;
      gap: 12px;
      align-items: center;
      flex-wrap: wrap;
    }

    select, button {
      padding: 10px 12px;
      border: 1px solid #ccc;
      border-radius: 6px;
      font-size: 14px;
    }

    button {
      cursor: pointer;
      background: #111;
      color: white;
      border: none;
    }

    button.secondary {
      background: #555;
    }

    .grid {
      display: grid;
      grid-template-columns: 1fr 1fr;
      gap: 16px;
    }

    textarea {
      width: 100%;
      height: 420px;
      padding: 14px;
      font-size: 14px;
      line-height: 1.5;
      border: 1px solid #ddd;
      border-radius: 8px;
      box-sizing: border-box;
      resize: vertical;
    }

    label {
      display: block;
      margin-bottom: 8px;
      font-weight: bold;
    }

    .footer {
      margin-top: 24px;
      color: #777;
      font-size: 14px;
    }

    @media (max-width: 800px) {
      .grid {
        grid-template-columns: 1fr;
      }
    }
  </style>
</head>
<body>
  <h1>AI Text Formatter</h1>
  <div class="subtitle">
    A simple web tool for cleaning messy text, removing extra spaces, and normalizing paragraphs.
  </div>

  <div class="toolbar">
    <select id="mode">
      <option value="paragraph">Preserve paragraphs</option>
      <option value="single_line">Single line</option>
    </select>

    <button onclick="formatText()">Format Text</button>
    <button class="secondary" onclick="copyResult()">Copy Result</button>
    <button class="secondary" onclick="clearText()">Clear</button>
  </div>

  <div class="grid">
    <div>
      <label for="input">Input</label>
      <textarea id="input" placeholder="Paste messy text here..."></textarea>
    </div>

    <div>
      <label for="output">Output</label>
      <textarea id="output" readonly placeholder="Formatted result will appear here..."></textarea>
    </div>
  </div>

  <div class="footer">
    Built with Go. Designed as a lightweight text cleanup and automation demo.
  </div>

  <script>
    async function formatText() {
      const text = document.getElementById("input").value;
      const mode = document.getElementById("mode").value;

      const response = await fetch("/api/format", {
        method: "POST",
        headers: {
          "Content-Type": "application/json"
        },
        body: JSON.stringify({ text, mode })
      });

      if (!response.ok) {
        alert("Failed to format text");
        return;
      }

      const data = await response.json();
      document.getElementById("output").value = data.result;
    }

    async function copyResult() {
      const output = document.getElementById("output");
      await navigator.clipboard.writeText(output.value);
      alert("Copied!");
    }

    function clearText() {
      document.getElementById("input").value = "";
      document.getElementById("output").value = "";
    }
  </script>
</body>
</html>
`
