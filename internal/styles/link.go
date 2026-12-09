package styles

import "github.com/charmbracelet/x/ansi"

// LinkText styles text as a link and makes it a terminal hyperlink to url.
// Without a url it's only styled.
func LinkText(text, url string) string {
	styled := Link().Render(text)
	if url == "" {
		return styled
	}
	return ansi.SetHyperlink(url) + styled + ansi.ResetHyperlink()
}
