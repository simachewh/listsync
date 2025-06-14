package spotifyclient

import (
	"context"

	"github.com/zmb3/spotify/v2"
)

func FetchUserPlaylists(client *spotify.Client) ([]spotify.SimplePlaylist, error) {
	playlistPage, err := client.CurrentUsersPlaylists(context.Background())
	if err != nil {
		return nil, err
	}
	return playlistPage.Playlists, nil
}
