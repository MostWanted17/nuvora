package fbhttp

import (
	"math"
	"strings"
	"sync"
	"time"
)

// Limite de tentativas de início de sessão.
//
// Depois de várias falhas seguidas, novas tentativas são recusadas (429)
// durante um período que duplica a cada falha, até um máximo. Há duas
// chaves independentes:
//   - nome de utilizador: não pode ser contornado mudando de IP;
//   - IP do cliente: trava quem experimenta muitos nomes diferentes. O IP
//     vem de X-Forwarded-For/X-Real-IP quando existem, por isso só é
//     fiável atrás de um proxy que substitua esses cabeçalhos.
//
// Um sucesso limpa a chave do utilizador. O bloqueio por utilizador é curto
// de propósito, para que um atacante não consiga bloquear uma conta por
// muito tempo.

type loginAttempt struct {
	fails int
	until time.Time
	last  time.Time
}

type loginLimiter struct {
	mu       sync.Mutex
	entries  map[string]*loginAttempt
	free     int           // falhas seguidas que activam o bloqueio
	base     time.Duration // primeiro bloqueio
	max      time.Duration // bloqueio máximo
	forget   time.Duration // esquece entradas inactivas há este tempo
	lastSwep time.Time
}

func newLoginLimiter(free int, base, maxBlock time.Duration) *loginLimiter {
	return &loginLimiter{
		entries: map[string]*loginAttempt{},
		free:    free,
		base:    base,
		max:     maxBlock,
		forget:  time.Hour,
	}
}

// wait returns how long the key is still blocked (0 when allowed).
func (l *loginLimiter) wait(key string, now time.Time) time.Duration {
	if key == "" {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	e := l.entries[key]
	if e == nil || !now.Before(e.until) {
		return 0
	}
	return e.until.Sub(now)
}

func (l *loginLimiter) fail(key string, now time.Time) {
	if key == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sweep(now)
	e := l.entries[key]
	if e == nil {
		e = &loginAttempt{}
		l.entries[key] = e
	}
	e.fails++
	e.last = now
	if over := e.fails - l.free + 1; over > 0 {
		d := time.Duration(float64(l.base) * math.Pow(2, float64(over-1)))
		if d > l.max || d <= 0 {
			d = l.max
		}
		e.until = now.Add(d)
	}
}

func (l *loginLimiter) success(key string) {
	l.mu.Lock()
	delete(l.entries, key)
	l.mu.Unlock()
}

func (l *loginLimiter) sweep(now time.Time) {
	if now.Sub(l.lastSwep) < time.Minute {
		return
	}
	l.lastSwep = now
	for k, e := range l.entries {
		if now.Sub(e.last) > l.forget && !now.Before(e.until) {
			delete(l.entries, k)
		}
	}
}

var (
	// 5 falhas por utilizador, depois 30 s, 1 min, 2 min... até 15 min.
	loginUserLimiter = newLoginLimiter(5, 30*time.Second, 15*time.Minute)
	// 20 falhas por IP, depois 1 min, 2 min... até 30 min.
	loginIPLimiter = newLoginLimiter(20, time.Minute, 30*time.Minute)
)

func loginUserKey(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}
