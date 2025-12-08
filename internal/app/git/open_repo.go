package git

func BuildUrl(repo string) string {
	url := "https://github.com/" + repo
	return url
}

func OpenRepo(repo string) tea.Cmd {
	return OpenBrowser(BuildUrl(repo))
}

