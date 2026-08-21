package tts

import "testing"

func TestFindVoiceIdByName(t *testing.T) {
	id, err := findVoiceIdByName("Andrew Multilingual")
	if err != nil || id == "" {
		t.Fatalf("expected to find voice id, got error: %v", err)
	}

	// Case-insensitivity check
	idLower, err := findVoiceIdByName("andrew multilingual")
	if err != nil || idLower != id {
		t.Fatalf("expected case-insensitive match, got id: %v, err: %v", idLower, err)
	}

	_, err = findVoiceIdByName("NonExistentVoiceXYZ")
	if err == nil {
		t.Fatal("expected error for non-existent voice")
	}
}

func TestPlayAudioNonExistentFile(t *testing.T) {
	err := PlayAudio("non_existent_file.mp3")
	if err == nil {
		t.Fatal("expected error when playing non-existent file")
	}
}
