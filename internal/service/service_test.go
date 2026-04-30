package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestConvertMorse проверяет логику автоматического определения направления и конвертации
func TestConvertMorse(t *testing.T) {
	assert := assert.New(t)
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:    "Текст в Морзе (кириллица)",
			input:   "СОС",
			want:    "... --- ...",
			wantErr: false,
		},
		{
			name:    "Пустая строка должна выдавать ошибку",
			input:   "",
			want:    "",
			wantErr: true,
		},
		{
			name:    "Невалидный код Морзе",
			input:   "----------",
			want:    "",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ConvertMorse(tt.input)

			if tt.wantErr {
				assert.Error(err)
				assert.Empty(got)
			} else {
				assert.NoError(err)
				assert.Equal(tt.want, got)
			}
		})
	}
}
