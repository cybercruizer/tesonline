package usecase

import (
	"testing"

	"tesonline/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestScoreAnswer(t *testing.T) {
	tests := []struct {
		name     string
		question domain.Soal
		answer   string
		correct  bool
		points   float64
	}{
		{
			name: "pilihan ganda benar",
			question: domain.Soal{Tipe: domain.TipeSoalPG, BobotPoin: 5, Opsi: []domain.OpsiJawaban{
				{ID: "right", IsCorrect: true}, {ID: "wrong"},
			}},
			answer: "right", correct: true, points: 5,
		},
		{
			name: "pilihan ganda salah",
			question: domain.Soal{Tipe: domain.TipeSoalPG, BobotPoin: 5, Opsi: []domain.OpsiJawaban{
				{ID: "right", IsCorrect: true}, {ID: "wrong"},
			}},
			answer: "wrong",
		},
		{
			name: "pilihan ganda kompleks mengabaikan urutan",
			question: domain.Soal{Tipe: domain.TipeSoalPGKompleks, BobotPoin: 7, Opsi: []domain.OpsiJawaban{
				{ID: "a", IsCorrect: true}, {ID: "b", IsCorrect: true}, {ID: "c"},
			}},
			answer: `["b","a"]`, correct: true, points: 7,
		},
		{
			name: "pilihan ganda kompleks tidak menerima duplikasi",
			question: domain.Soal{Tipe: domain.TipeSoalPGKompleks, BobotPoin: 7, Opsi: []domain.OpsiJawaban{
				{ID: "a", IsCorrect: true}, {ID: "b", IsCorrect: true},
			}},
			answer: `["a","a"]`,
		},
		{
			name: "isian tidak peka kapitalisasi dan spasi",
			question: domain.Soal{Tipe: domain.TipeSoalIsian, BobotPoin: 3, Opsi: []domain.OpsiJawaban{
				{Konten: "Jakarta", IsCorrect: true},
			}},
			answer: "  jaKarta  ", correct: true, points: 3,
		},
		{
			name: "benar salah",
			question: domain.Soal{Tipe: domain.TipeSoalBenarSalah, BobotPoin: 2, Opsi: []domain.OpsiJawaban{
				{ID: "benar", IsCorrect: true}, {ID: "salah"},
			}},
			answer: "benar", correct: true, points: 2,
		},
		{
			name:     "essay menunggu penilaian manual",
			question: domain.Soal{Tipe: domain.TipeSoalEssay, BobotPoin: 10},
			answer:   "jawaban",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			correct, points := scoreAnswer(tt.question, tt.answer)
			require.Equal(t, tt.correct, correct)
			require.Equal(t, tt.points, points)
		})
	}
}
