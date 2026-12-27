package myradio_test

import (
	"testing"

	myradio "github.com/UniversityRadioYork/myradio-go"
)

func TestGetPodcast(t *testing.T) {
	session, err := myradio.MockSession([]byte(`{"podcast_id":42,"title":"Breakfast","uri":"episode.mp3"}`))
	if err != nil {
		t.Fatal(err)
	}

	for name, get := range map[string]func(int) (*myradio.Podcast, error){
		"GetPodcast": session.GetPodcast,
		"Get":        session.Get,
	} {
		t.Run(name, func(t *testing.T) {
			podcast, err := get(42)
			if err != nil {
				t.Fatal(err)
			}
			if podcast == nil || podcast.PodcastID != 42 || podcast.Title != "Breakfast" || podcast.File != "episode.mp3" {
				t.Errorf("unexpected podcast: %+v", podcast)
			}
		})
	}
}
