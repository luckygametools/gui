package user

const SYS_AD_FILE_PATH = "sysad.json"

type Ad struct {
	Position   string   `json:"position"`
	Imgs       []string `json:"imgs"`
	Note       string   `json:"note"`
	TargetType string   `json:"targetType"`
	TargetUrl  string   `json:"targetUrl"`
}

type SysAd struct {
	Version string   `json:"version"`
	Notices []string `json:"notices"`
	Ads     []Ad     `json:"ads"`
}

type NoticeOfSeen struct {
	Notice string `json:"notice"`
	Viewed bool   `json:"viewed"`
}

type MySysAd struct {
	LastVersion   string         `json:"lastVersion"`
	NoticeOfSeens []NoticeOfSeen `json:"noticeOfSeens"`
	Ads           []Ad           `json:"ads"`
}
