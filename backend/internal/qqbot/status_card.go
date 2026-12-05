package qqbot

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

type StatusCardFontLoader func() ([]byte, error)

func (s *Service) SetStatusCardFont(load StatusCardFontLoader) {
	s.statusFont = sync.OnceValues(func() (*opentype.Font, error) {
		data, err := load()
		if err != nil {
			return nil, err
		}
		return opentype.Parse(data)
	})
}

const (
	statusCardRows = 8
	cardWidth      = 760
	cardRowHeight  = 118
	cardBodyTop    = 310
	// Mirror the light rose shell used by the site (frontend/src/styles/rose-shell.css).
	cardPaper cardColor = 0xfffdfd
	cardInk   cardColor = 0x4d3740
	cardMuted cardColor = 0x79606b
	cardLine  cardColor = 0xeddee3
	cardRose  cardColor = 0xa34f6a
	cardBlush cardColor = 0xf9e8ee
)

type cardColor uint32

func (c cardColor) ink() *image.Uniform {
	return image.NewUniform(color.RGBA{R: uint8(c >> 16), G: uint8(c >> 8), B: uint8(c), A: 255})
}

// Order determines the incident queue. A new or missing state is always unassessed.
func cardSeverity(health string) int {
	switch health {
	case "critical":
		return 0
	case "warning":
		return 1
	case "healthy":
		return 2
	default:
		return 3
	}
}

var cardBands = [...]struct {
	label            string
	ink, color, wash cardColor
	height           int
}{
	{"异常", 0x982d53, 0xcf5b7e, 0xfbe4ec, 26},
	{"需关注", 0x805112, 0xc89345, 0xfbf0db, 18},
	{"健康", 0x286957, 0x4c9a81, 0xe6f3ed, 10},
	{"样本不足", 0x655c69, 0xa59ca8, 0xf0ecf1, 3},
}

type statusCardCanvas struct {
	*image.RGBA
	faces map[int]font.Face
}

func (c statusCardCanvas) box(x, y, w, h int, fill cardColor) {
	draw.Draw(c.RGBA, image.Rect(x, y, x+w, y+h), fill.ink(), image.Point{}, draw.Src)
}

func (c statusCardCanvas) roundedBox(x, y, w, h int, radius float32, fill cardColor) {
	p := vector.NewRasterizer(w, h)
	right, bottom := float32(w), float32(h)
	p.MoveTo(radius, 0)
	p.LineTo(right-radius, 0)
	p.QuadTo(right, 0, right, radius)
	p.LineTo(right, bottom-radius)
	p.QuadTo(right, bottom, right-radius, bottom)
	p.LineTo(radius, bottom)
	p.QuadTo(0, bottom, 0, bottom-radius)
	p.LineTo(0, radius)
	p.QuadTo(0, 0, radius, 0)
	p.ClosePath()
	p.Draw(c.RGBA, image.Rect(x, y, x+w, y+h), fill.ink(), image.Point{})
}

func (c statusCardCanvas) masthead(site string) {
	site = strings.Join(strings.Fields(site), " ")
	if site == "" {
		site = "Sub2API"
	}
	// Five small petals mark the site name without borrowing a provider's logo.
	p := vector.NewRasterizer(40, 40)
	for i := range 5 {
		sin, cos := math.Sincos(float64(i) * 2 * math.Pi / 5)
		turn := func(x, y float64) (float32, float32) { return float32(20 + x*cos - y*sin), float32(20 + x*sin + y*cos) }
		p.MoveTo(20, 20)
		a, b := turn(-14, -13)
		d, e := turn(-1, -29)
		f, g := turn(2, -9)
		p.CubeTo(a, b, d, e, f, g)
		p.ClosePath()
	}
	p.Draw(c.RGBA, image.Rect(35, 20, 75, 60), cardRose.ink(), image.Point{})
	c.text(86, 51, 322, 28, cardRose, site)
	w := min(322, font.MeasureString(c.faces[28], site).Ceil())
	c.box(101+w, 30, 1, 23, 0xe1bccc)
	c.text(116+w, 49, 134, 20, cardMuted, "渠道简报")
}

func (c statusCardCanvas) text(x, baseline, width, size int, ink cardColor, label string) {
	label = strings.Join(strings.Fields(label), " ")
	d := font.Drawer{Dst: c.RGBA, Face: c.faces[size], Src: ink.ink(), Dot: fixed.P(x, baseline)}
	if d.MeasureString(label).Ceil() > width {
		runes := []rune(label)
		n := sort.Search(len(runes), func(n int) bool { return d.MeasureString(string(runes[:n+1])+"…").Ceil() > width })
		label = string(runes[:n]) + "…"
	}
	d.DrawString(label)
}

func (c statusCardCanvas) ring(counts [4]int, total int) {
	const diameter, center, outer, inner = 146, 73, 72, 59
	bounds := image.Rect(570, 35, 570+diameter, 35+diameter)
	start := -math.Pi / 2
	for i, n := range counts {
		if n == 0 {
			continue
		}
		sweep := float64(n) / float64(total) * 2 * math.Pi
		gap := 0.0
		if n != total {
			gap = min(0.035, sweep/4)
		}
		from, to := start+gap/2, start+sweep-gap/2
		steps := int(math.Ceil((to - from) * outer / 2))
		path := vector.NewRasterizer(diameter, diameter)
		for _, radius := range []float64{outer, inner} {
			for j := 0; j <= steps; j++ {
				angle := from + (to-from)*float64(j)/float64(steps)
				if radius == inner {
					angle = to - (angle - from)
				}
				sin, cos := math.Sincos(angle)
				x, y := float32(center+radius*cos), float32(center+radius*sin)
				if radius == outer && j == 0 {
					path.MoveTo(x, y)
				} else {
					path.LineTo(x, y)
				}
			}
		}
		path.ClosePath()
		path.Draw(c.RGBA, bounds, cardBands[i].color.ink(), image.Point{})
		start += sweep
	}
	centered := func(y, size int, ink cardColor, s string) {
		w := font.MeasureString(c.faces[size], s).Ceil()
		c.text(bounds.Min.X+center-w/2, y, w+1, size, ink, s)
	}
	centered(111, 34, cardInk, fmt.Sprintf("%.0f%%", 100*float64(counts[2])/float64(total)))
	centered(138, 18, cardMuted, "健康占比")
}

type cardPlatformTally struct{ healthy, total int }

func (c statusCardCanvas) channel(y int, g ChannelStatusGroup, platformCount cardPlatformTally) {
	band := cardBands[cardSeverity(g.Health)]
	c.text(36, y+33, 554, 28, cardInk, g.Name)
	badgeWidth := font.MeasureString(c.faces[20], band.label).Ceil() + 24
	c.roundedBox(cardWidth-36-badgeWidth, y+7, badgeWidth, 35, 11, band.wash)
	c.text(cardWidth-24-badgeWidth, y+32, badgeWidth-20, 20, band.ink, band.label)
	platform := strings.TrimSpace(g.Platform)
	if platform == "" {
		platform = "其他渠道"
	}
	c.text(36, y+64, 682, 20, cardMuted, fmt.Sprintf("%s · 分组倍率 %g× · 平台健康 %d/%d", platform, g.Rate, platformCount.healthy, platformCount.total))
	ttft, cache := "—", "—"
	if ms := g.Metrics.TTFTP50Ms; ms != nil {
		ttft = fmt.Sprintf("%.2f s", float64(*ms)/1000)
	}
	if rate := g.Metrics.CacheRate; rate != nil {
		cache = fmt.Sprintf("%.1f%%", *rate*100)
	}
	c.text(36, y+96, 228, 20, cardInk, "首 Token   "+ttft)
	c.text(249, y+96, 184, 20, cardInk, "缓存率   "+cache)
	for k, h := range g.History {
		b := cardBands[cardSeverity(h)]
		c.box(441+k*16, y+95-b.height, 11, b.height, b.color)
	}
	c.box(36, y+cardRowHeight-1, cardWidth-72, 1, cardLine)
}

func renderStatusCard(report *ChannelStatusReport, typeface *opentype.Font, page int, alias string) ([]byte, error) {
	groups := append([]ChannelStatusGroup(nil), report.Groups...)
	pages := (len(groups) + statusCardRows - 1) / statusCardRows
	if page < 1 || page > pages {
		return nil, fmt.Errorf("invalid status card page")
	}
	sort.SliceStable(groups, func(i, j int) bool { return cardSeverity(groups[i].Health) < cardSeverity(groups[j].Health) })
	var counts [4]int
	platforms := make(map[string]cardPlatformTally)
	for _, g := range groups {
		counts[cardSeverity(g.Health)]++
		tally := platforms[g.Platform]
		tally.total++
		if g.Health == "healthy" {
			tally.healthy++
		}
		platforms[g.Platform] = tally
	}
	rows := groups[(page-1)*statusCardRows : min(page*statusCardRows, len(groups))]
	footer := cardBodyTop + len(rows)*cardRowHeight
	height := footer + 113
	if page < pages {
		height += 45
	}
	c := statusCardCanvas{image.NewRGBA(image.Rect(0, 0, cardWidth, height)), map[int]font.Face{}}
	for _, size := range []int{18, 20, 24, 28, 34, 46} {
		face, err := opentype.NewFace(typeface, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
		if err != nil {
			return nil, err
		}
		c.faces[size] = face
		defer func() { _ = face.Close() }()
	}
	c.box(0, 0, cardWidth, height, cardPaper)
	c.box(0, 0, cardWidth, 222, cardBlush)
	c.box(0, 0, cardWidth, 5, 0xeab5c8)
	c.box(0, 221, cardWidth, 1, cardLine)
	c.masthead(report.SiteName)
	headline := "渠道运行正常"
	switch {
	case counts[0]+counts[1] > 0:
		headline = fmt.Sprintf("%d 条渠道需关注", counts[0]+counts[1])
	case counts[3] == len(groups):
		headline = "等待渠道样本"
	case counts[3] > 0:
		headline = "部分渠道待采样"
	}
	c.text(34, 117, 520, 46, cardInk, headline)
	c.text(36, 165, 518, 24, cardMuted, fmt.Sprintf("异常 %d · 需关注 %d · 健康 %d · 待采样 %d", counts[0], counts[1], counts[2], counts[3]))
	c.ring(counts, len(groups))
	stamp := "暂无更新时间"
	if !report.UpdatedAt.IsZero() {
		stamp = report.UpdatedAt.In(time.FixedZone("CST", 8*3600)).Format("01.02  15:04") + " 北京时间"
	}
	if report.Backfilling {
		stamp += "  ·  数据回填中"
	} else if report.PartialCoverage {
		stamp += "  ·  部分时段有数据"
	}
	c.text(36, 204, 685, 18, cardMuted, stamp)
	c.text(36, 267, 385, 28, cardInk, "渠道明细")
	c.text(36, 294, 396, 18, cardMuted, "按状态排序  ·  首 Token 为 P50")
	c.text(441, 268, 280, 20, cardInk, "最近 90 分钟走势")
	c.text(441, 294, 290, 18, cardMuted, "每格 5 分钟  ·  右侧最新")
	c.box(36, 307, cardWidth-72, 2, 0xe4becd)
	for i, g := range rows {
		c.channel(cardBodyTop+i*cardRowHeight, g, platforms[g.Platform])
	}
	c.box(0, footer, cardWidth, height-footer, 0xfff7fa)
	for i, band := range cardBands {
		x := 36 + i*142
		c.box(x, footer+42-band.height, 10, band.height, band.color)
		c.text(x+20, footer+43, 112, 20, cardMuted, band.label)
	}
	c.text(36, footer+89, 600, 20, cardMuted, fmt.Sprintf("共 %d 条渠道", len(groups)))
	c.text(591, footer+89, 134, 20, cardInk, fmt.Sprintf("第 %d/%d 页", page, pages))
	if page < pages {
		cmd := fmt.Sprintf("%s %d", alias, page+1)
		c.text(36, footer+128, 122, 20, cardMuted, "下一页指令")
		// A 32-character CJK alias still fits at this size if it occupies its own line.
		if font.MeasureString(c.faces[20], cmd).Ceil() > 550 {
			c.text(36, footer+149, 690, 18, cardInk, cmd)
		} else {
			c.text(152, footer+128, 565, 20, cardInk, cmd)
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, c.RGBA); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
