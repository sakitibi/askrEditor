package auth

import (
	"math/rand"
	"time"
)

func GetRandomEntry[K comparable, V any](m map[K]V) (K, V, bool) {
	// 要素が空なら false を返す
	if len(m) == 0 {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}

	// キーをスライスに格納
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	// ランダムにインデックスを選択
	rand.New(rand.NewSource(time.Now().UnixNano()))
	randomKey := keys[rand.Intn(len(keys))]

	return randomKey, m[randomKey], true
}

func MapactionsFunc() map[string]string {
	var Mapactions = map[string]string{
		"ようこそ を英語であらわせ":                 "welcome",
		"〜に を英語であらわせ":                   "to",
		"学校 を英語であらわせ":                   "school",
		"数字 を英語であらわせ":                   "number",
		"よく を英語であらわせ":                   "often",
		"すみません を英語であらわせ(ピリオド無し)":        "Excuse me",
		"xの値を求めろ x(11 + x) = 60":        "x = 4",
		"xの値を求めろ x + 5x = 96":           "x = 16",
		"〜ですね。 を英語であらわせ":                "Sounds",
		"ちょっとまって を英語であらわせ(ピリオド無し)":      "Just a moment",
		"xの値を求めろ  √(2026 - 1) - x = 96": "x = -51",
	}
	return Mapactions
}
