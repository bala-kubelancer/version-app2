package main

import (
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"strings"
)

// autoVersion reads the current git tag / commit from this repo.
func autoVersion() string {
	out, err := exec.Command("git", "describe", "--tags", "--always").Output()
	if err != nil {
		return "GREEN"
	}
	return strings.TrimSpace(string(out))
}

var version = autoVersion()

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		html := `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <title>App Version</title>
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <style>
    * { box-sizing: border-box; margin: 0; padding: 0; }

    body {
      font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
      min-height: 100vh;
      display: flex;
      align-items: center;
      justify-content: center;
      background:
        radial-gradient(circle at 0% 0%, #08cfc215 0, transparent 55%),
        radial-gradient(circle at 100% 100%, #ec489915 0, transparent 50%),
        radial-gradient(circle at 50% 20%, #8263f115 0, transparent 45%),
        #020617;
      color: #e5e7eb;
    }

    .card {
      position: relative;
      padding: 3rem 4rem;
      border-radius: 1.75rem;
      background: radial-gradient(circle at bottom right, #020617, #020617 60%, #111827 100%);
      border: 1px solid rgba(129, 140, 248, 0.8);
      box-shadow:
        0 0 0 1px rgba(15, 23, 42, 0.9),
        0 30px 90px rgba(15, 23, 42, 0.95);
      text-align: center;
      max-width: 520px;
      width: min(90%, 520px);
      overflow: hidden;
    }

    /* animated neon border */
    .card::before {
      content: "";
      position: absolute;
      inset: -2px;
      border-radius: inherit;
      background:
        linear-gradient(120deg, #f97316, #ec4899, #18a39fff, #a855f7, #08e481ff);
      filter: blur(10px);
      opacity: 0.7;
      z-index: -1;
      animation: border-pulse 4s ease-in-out infinite;
    }

    @keyframes border-pulse {
      0%, 100% { opacity: 0.4; transform: scale(1); }
      50%      { opacity: 1;   transform: scale(1.03); }
    }

    .badge {
      display: inline-block;
      padding: 0.25rem 0.9rem;
      border-radius: 999px;
      font-size: 0.75rem;
      letter-spacing: 0.16em;
      text-transform: uppercase;
      margin-bottom: 1.2rem;
      background: rgba(129, 140, 248, 0.1);
      border: 1px solid rgba(129, 140, 248, 0.9);
      color: #e0e7ff;
    }

    .version {
      font-size: clamp(2.3rem, 6vw, 3.3rem);
      font-weight: 800;
      letter-spacing: 0.22em;
      text-transform: uppercase;
      background: linear-gradient(90deg, #07f99cff, #40d61eff, #08e8d1ff);
      -webkit-background-clip: text;
      background-clip: text;
      color: transparent;
      margin-bottom: 1.1rem;
    }

    /* Typewriter version number */
    .version-number-wrapper {
      display: flex;
      justify-content: center;
      margin-bottom: 1.6rem;
    }

    .version-number {
      font-family: "SF Mono", Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;
      font-size: clamp(3.2rem, 8.5vw, 5rem);
      font-weight: 800;
      color: #e5e7eb;
      white-space: nowrap;
      overflow: hidden;
      border-right: 4px solid #f97316; /* cursor */
      padding-right: 0.25em;
      box-shadow:
        0 0 10px #16f938ff,
        0 0 18px #ec4899,
        0 0 30px rgba(11, 143, 158, 0.8);
      animation:
        typing 2.5s steps(10, end) infinite alternate,
        cursor-blink 0.65s step-end infinite;
    }

    /* Up to ~10 characters – works fine for typical tags like v1.0.6, v2.0.10, etc. */
    @keyframes typing {
      0%   { width: 0ch; }
      40%  { width: 10ch; }
      100% { width: 10ch; }
    }

    @keyframes cursor-blink {
      0%, 49%   { border-color: #f97316; }
      50%, 100% { border-color: transparent; }
    }

    .desc {
      font-size: 0.98rem;
      color: #e5e7eb;
      opacity: 0.9;
      max-width: 26rem;
      margin: 0 auto;
    }

    .footer {
      margin-top: 2rem;
      font-size: 0.8rem;
      color: #9ca3af;
    }
  </style>
</head>
<body>
  <div class="card">
    <div class="badge">Application Build</div>
    <div class="version">VERSION</div>

    <div class="version-number-wrapper">
      <div class="version-number">` + version + `</div>
    </div>

    <p class="desc">
      Simple <strong>Demo APP</strong> using Go lang running over HTTP.
    </p>

    <div class="footer">Listening on http://localhost:8080</div>
  </div>
</body>
</html>`

		fmt.Fprint(w, html)
	})

	log.Printf("Version2 running with version=%s", version)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
