package main

import "testing"

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		title   string
		wantErr bool
	}{
		{name: "タイトルがある", title: "牛乳を買う", wantErr: false},
		{name: "タイトルが空", title: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate(tt.title)
			if gotErr := err != nil; gotErr != tt.wantErr {
				t.Errorf("got err %v, want error %t", err, tt.wantErr)
			}
		})
	}
}
