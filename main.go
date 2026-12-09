package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
)

const Size = 5 // papan 5x5

// State adalah data permainan yang dikirim ke browser sebagai JSON.
type State struct {
	Board  [Size * Size]string `json:"board"`
	Turn   string              `json:"turn"`
	Over   bool                `json:"over"`
	Winner string              `json:"winner"` // "X", "O", atau "" (seri / belum selesai)
	Line   []int               `json:"line"`   // kotak pemenang
	Scores map[string]int      `json:"scores"` // X, O, D (seri)
	WinLen int                 `json:"winLen"`
	Size   int                 `json:"size"`
}

// Game membungkus State dengan mutex agar aman diakses banyak request.
type Game struct {
	mu sync.Mutex
	st State
}

func NewGame() *Game {
	g := &Game{}
	g.st.Scores = map[string]int{"X": 0, "O": 0, "D": 0}
	g.st.WinLen = 4
	g.st.Size = Size
	g.newRound()
	return g
}

// newRound mengosongkan papan untuk ronde baru (skor tetap).
func (g *Game) newRound() {
	for i := range g.st.Board {
		g.st.Board[i] = ""
	}
	g.st.Turn = "X"
	g.st.Over = false
	g.st.Winner = ""
	g.st.Line = nil
}

// findLine mencari WinLen simbol berurutan ke 4 arah.
func (g *Game) findLine() []int {
	b := g.st.Board
	L := g.st.WinLen
	dirs := [4][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}}
	for r := 0; r < Size; r++ {
		for c := 0; c < Size; c++ {
			p := b[r*Size+c]
			if p == "" {
				continue
			}
			for _, d := range dirs {
				line := []int{r*Size + c}
				for k := 1; k < L; k++ {
					rr, cc := r+d[0]*k, c+d[1]*k
					if rr < 0 || rr >= Size || cc < 0 || cc >= Size || b[rr*Size+cc] != p {
						break
					}
					line = append(line, rr*Size+cc)
				}
				if len(line) == L {
					return line
				}
			}
		}
	}
	return nil
}

func (g *Game) full() bool {
	for _, c := range g.st.Board {
		if c == "" {
			return false
		}
	}
	return true
}

// move menjalankan satu langkah; mengembalikan error jika tidak valid.
func (g *Game) move(i int) error {
	if g.st.Over {
		return fmt.Errorf("ronde sudah selesai")
	}
	if i < 0 || i >= Size*Size {
		return fmt.Errorf("kotak di luar papan")
	}
	if g.st.Board[i] != "" {
		return fmt.Errorf("kotak sudah terisi")
	}
	g.st.Board[i] = g.st.Turn

	if line := g.findLine(); line != nil {
		g.st.Over, g.st.Winner, g.st.Line = true, g.st.Turn, line
		g.st.Scores[g.st.Turn]++
	} else if g.full() {
		g.st.Over = true
		g.st.Scores["D"]++
	} else if g.st.Turn == "X" {
		g.st.Turn = "O"
	} else {
		g.st.Turn = "X"
	}
	return nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func main() {
	game := NewGame()
	mux := http.NewServeMux()

	// Halaman utama
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page)
	})

	// GET /api/state -> keadaan permainan
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		game.mu.Lock()
		defer game.mu.Unlock()
		writeJSON(w, 200, game.st)
	})

	// POST /api/move {"index": 12}
	mux.HandleFunc("/api/move", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "gunakan POST", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Index int `json:"index"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, 400, map[string]string{"error": "JSON tidak valid"})
			return
		}
		game.mu.Lock()
		defer game.mu.Unlock()
		if err := game.move(req.Index); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, game.st)
	})

	// POST /api/new {"winLen": 4|5, "resetScores": true|false}
	mux.HandleFunc("/api/new", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "gunakan POST", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			WinLen      int  `json:"winLen"`
			ResetScores bool `json:"resetScores"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		game.mu.Lock()
		defer game.mu.Unlock()
		if req.WinLen == 4 || req.WinLen == 5 {
			game.st.WinLen = req.WinLen
		}
		if req.ResetScores {
			game.st.Scores = map[string]int{"X": 0, "O": 0, "D": 0}
		}
		game.newRound()
		writeJSON(w, 200, game.st)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Println("Nama : AIDIL")
	fmt.Println("NIM  : D0426311")
	fmt.Printf("Tic Tac Toe 5x5 berjalan di http://localhost:%s\n", port)
	fmt.Println("Tekan Ctrl+C untuk berhenti.")
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

// page adalah tampilan HTML yang menampilkan state dari server Go.
const page = `<!doctype html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Tic Tac Toe 5×5 (Go)</title>
<style>
:root{--bg:#e9eff6;--surface:#fff;--ink:#14213d;--muted:#5b6b86;--line:#c5d0e0;--x:#2447d6;--o:#c76d00;--win:#d3f3e1;--accent:#14213d;--accent-ink:#fff;color-scheme:light}
@media (prefers-color-scheme:dark){:root{--bg:#0f1624;--surface:#182238;--ink:#e8eefb;--muted:#93a3c0;--line:#2c3a58;--x:#7da0ff;--o:#ffb454;--win:#173a2c;--accent:#e8eefb;--accent-ink:#0f1624;color-scheme:dark}}
*{box-sizing:border-box}
body{margin:0;min-height:100vh;background:var(--bg);color:var(--ink);font-family:system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;display:flex;justify-content:center;padding:20px 14px 32px}
main{width:100%;max-width:460px}
h1{font-size:clamp(1.8rem,7vw,2.4rem);font-weight:800;letter-spacing:-.02em;margin:4px 0 14px}
.rules{display:flex;gap:6px;margin-bottom:14px;background:var(--surface);border:1px solid var(--line);border-radius:12px;padding:4px}
.rules button{flex:1;border:0;background:transparent;color:var(--muted);font:inherit;font-weight:700;padding:9px 8px;border-radius:9px;cursor:pointer}
.rules button[aria-pressed="true"]{background:var(--accent);color:var(--accent-ink)}
.score{display:grid;grid-template-columns:repeat(3,1fr);gap:8px;margin-bottom:14px}
.score div{background:var(--surface);border:1px solid var(--line);border-radius:12px;padding:8px;text-align:center}
.score b{display:block;font-size:1.5rem;line-height:1.1}
.score span{font-size:.85rem;color:var(--muted)}
.sx b{color:var(--x)}.so b{color:var(--o)}
.id{margin:0 0 8px;padding:10px 12px;background:var(--surface);border:1px solid var(--line);border-radius:12px;font-size:.95rem;line-height:1.5}
.id b{font-weight:700}
#status{font-size:1.15rem;font-weight:700;margin:0 0 12px;min-height:1.6em}
.x{color:var(--x)}.o{color:var(--o)}
#board{display:grid;grid-template-columns:repeat(5,1fr);gap:6px;background:var(--line);padding:6px;border-radius:16px}
.cell{aspect-ratio:1;border:0;border-radius:10px;background:var(--surface);color:var(--ink);font:inherit;font-weight:800;font-size:clamp(1.6rem,9vw,2.6rem);cursor:pointer;display:flex;align-items:center;justify-content:center;padding:0}
.cell:hover:not(:disabled){background:var(--bg)}
.cell:disabled{cursor:default}
.cell.win{background:var(--win)}
button:focus-visible{outline:3px solid var(--x);outline-offset:2px}
.actions{display:flex;gap:8px;margin-top:16px}
.actions button{flex:1;font:inherit;font-weight:700;padding:12px;border-radius:12px;cursor:pointer;border:1px solid var(--line);background:var(--surface);color:var(--ink)}
.actions .primary{background:var(--accent);color:var(--accent-ink);border-color:var(--accent)}
</style>
</head>
<body>
<main>
<div class="id"><b>Nama:</b> AIDIL<br><b>NIM:</b> D0426311</div>
<h1>Tic Tac Toe 5×5</h1>
<div class="rules" role="group" aria-label="Aturan menang">
  <button type="button" data-len="4">Menang 4 berurutan</button>
  <button type="button" data-len="5">Menang 5 berurutan</button>
</div>
<div class="score">
  <div class="sx"><b id="sx">0</b><span>Pemain X</span></div>
  <div><b id="sd">0</b><span>Seri</span></div>
  <div class="so"><b id="so">0</b><span>Pemain O</span></div>
</div>
<p id="status" role="status" aria-live="polite"></p>
<div id="board"></div>
<div class="actions">
  <button type="button" class="primary" id="again">Ronde baru</button>
  <button type="button" id="reset">Reset skor</button>
</div>
</main>
<script>
var boardEl = document.getElementById('board');
var statusEl = document.getElementById('status');
var cells = [];

function api(path, body) {
  return fetch(path, body === undefined ? {} : {
    method: 'POST',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify(body)
  }).then(function (r) { return r.json(); });
}

function mark(p) { return '<span class="' + p.toLowerCase() + '">' + p + '</span>'; }

function render(s) {
  if (s.error) { statusEl.textContent = s.error; return; }
  for (var i = 0; i < s.board.length; i++) {
    var v = s.board[i];
    cells[i].textContent = v;
    cells[i].className = 'cell' + (v ? ' ' + v.toLowerCase() : '') +
      (s.line && s.line.indexOf(i) > -1 ? ' win' : '');
    cells[i].disabled = s.over || !!v;
    cells[i].setAttribute('aria-label', 'Kotak ' + (i + 1) + (v ? ', ' + v : ', kosong'));
  }
  document.getElementById('sx').textContent = s.scores.X;
  document.getElementById('so').textContent = s.scores.O;
  document.getElementById('sd').textContent = s.scores.D;
  document.querySelectorAll('.rules button').forEach(function (b) {
    b.setAttribute('aria-pressed', String(parseInt(b.dataset.len, 10) === s.winLen));
  });
  if (s.over) {
    statusEl.innerHTML = s.winner ? 'Pemain ' + mark(s.winner) + ' menang!' : 'Permainan seri.';
  } else {
    statusEl.innerHTML = 'Giliran pemain ' + mark(s.turn);
  }
}

for (var i = 0; i < 25; i++) {
  (function (idx) {
    var b = document.createElement('button');
    b.type = 'button';
    b.className = 'cell';
    b.addEventListener('click', function () { api('/api/move', {index: idx}).then(render); });
    boardEl.appendChild(b);
    cells.push(b);
  })(i);
}

document.getElementById('again').addEventListener('click', function () {
  api('/api/new', {}).then(render);
});
document.getElementById('reset').addEventListener('click', function () {
  api('/api/new', {resetScores: true}).then(render);
});
document.querySelectorAll('.rules button').forEach(function (b) {
  b.addEventListener('click', function () {
    api('/api/new', {winLen: parseInt(b.dataset.len, 10), resetScores: true}).then(render);
  });
});

api('/api/state').then(render);
</script>
</body>
</html>`