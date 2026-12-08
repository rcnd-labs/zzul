package web

import (
	"bytes"
	_ "embed"
	"html/template"
)

//go:embed templates/page.html
var pageHTML string

type page struct {
	Icon  template.HTML
	Title string
	Text  string
	Retry bool
}

func render(p page) []byte {
	var b bytes.Buffer
	if err := template.Must(template.New("page").Parse(pageHTML)).Execute(&b, p); err != nil {
		panic(err) // 고정된 입력이므로 빌드의 잘못이다
	}
	return b.Bytes()
}

// 안내 화면 W01~W04 (02_ux_design 3장).
var (
	notFound = render(page{`<circle cx="11" cy="11" r="7"/><path d="M20 20l-4-4"/>`,
		"주소를 찾을 수 없습니다", "받은 주소를 다시 확인해 주세요.", false})
	expired = render(page{`<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3.5 2"/>`,
		"사용 기간이 끝난 주소입니다", "보낸 곳에 문의해 주세요.", false})
	disabled = render(page{`<circle cx="12" cy="12" r="9"/><path d="M5.7 5.7l12.6 12.6"/>`,
		"사용이 중지된 주소입니다", "보낸 곳에 문의해 주세요.", false})
	unavailable = render(page{`<path d="M20 12a8 8 0 1 1-2.4-5.7"/><path d="M20 4v5h-5"/>`,
		"지금은 연결할 수 없습니다", "잠시 후 다시 시도해 주세요.", true})
)
