package qqbot

import (
	"bytes"
	"context"
	"encoding/json"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestStatusCardAliasRouting(t *testing.T) {
	for _, alias := range []string{"/status", "/监控"} {
		c := DefaultConfig()
		if alias != "/status" {
			c.StatusCardCommand = alias
		}
		require.NoError(t, c.validateStatusCardCommand())
		e := c.statusCardEvent(Event{Content: alias + " 2"})
		require.True(t, shouldQueueGroupMessage(groupMessageCreate, e))
		name, arg := command(e.Content)
		require.Equal(t, statusCardAction, name)
		require.Equal(t, "2", arg)
		e = c.statusCardEvent(Event{Content: "<@other> " + alias})
		require.False(t, unmentionedGroupCommand(e))
		require.True(t, isBuiltinOrCustomCommand(e, nil))
	}
	c := Config{CustomCommands: []CustomCommand{{Command: "/status", Reply: "legacy", Enabled: true}}}
	require.Equal(t, "/status", c.statusCardEvent(Event{Content: "/status"}).Content)
	for _, alias := range []string{"/status", "/签到", "/two words", "plain"} {
		c.StatusCardCommand = alias
		require.Error(t, c.validateStatusCardCommand())
	}
}

func TestStatusCardPassiveMediaDelivery(t *testing.T) {
	c := DefaultConfig()
	c.StatusCardCommand = "/监控"
	report := channelStatusFixture()
	metric := func(ttft int64, cache float64) ChannelStatusMetric {
		return ChannelStatusMetric{HasRequests: true, TTFTP50Ms: &ttft, CacheRate: &cache}
	}
	report.Groups = []ChannelStatusGroup{
		{Name: "Claude 标准", Platform: "Anthropic", Rate: 0.6, Health: "healthy", Metrics: metric(1280, .7625)},
		{Name: "Claude 备用", Platform: "Anthropic", Rate: 0.8, Health: "warning", Metrics: metric(3700, .618)},
		{Name: "Codex Plus", Platform: "OpenAI", Rate: 0.07, Health: "healthy", Metrics: metric(920, .881)},
		{Name: "Codex Pro", Platform: "OpenAI", Rate: 0.13, Health: "critical", Metrics: metric(6900, .432)},
		{Name: "生图专线", Platform: "OpenAI", Rate: 1, Health: "unknown"},
	}
	for i := range report.Groups {
		for k := range report.Groups[i].History {
			if k > i {
				report.Groups[i].History[k] = "healthy"
			}
			if k > 12 {
				report.Groups[i].History[k] = report.Groups[i].Health
			}
			if i == 4 {
				report.Groups[i].History[k] = "unknown"
			}
		}
	}
	var files, messages int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			_, _ = w.Write([]byte(`{"access_token":"test","expires_in":7200}`))
		case "/v2/groups/group/files":
			var upload struct {
				FileData []byte `json:"file_data"`
				Send     bool   `json:"srv_send_msg"`
				Name     string `json:"file_name"`
			}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&upload))
			require.False(t, upload.Send)
			require.Equal(t, "image.png", upload.Name)
			image, err := png.Decode(bytes.NewReader(upload.FileData))
			require.NoError(t, err)
			require.Equal(t, cardWidth, image.Bounds().Dx())
			// The last slot on each row has the fixture's current state. Check
			// the actual PNG so the priority order and missing-data mark are covered.
			for i, severity := range []int{0, 1, 2, 2, 3} {
				pixel := image.At(441+17*16, cardBodyTop+i*cardRowHeight+94)
				require.Equal(t, cardBands[severity].color.ink().C, color.RGBAModel.Convert(pixel))
			}
			require.Less(t, len(upload.FileData), maxGeneratedImageBytes)
			if path := os.Getenv("QQBOT_STATUS_PREVIEW"); path != "" {
				require.NoError(t, os.WriteFile(path, upload.FileData, 0600))
			}
			files++
			_, _ = w.Write([]byte(`{"file_info":"card"}`))
		case "/v2/groups/group/messages":
			var msg map[string]any
			require.NoError(t, json.NewDecoder(r.Body).Decode(&msg))
			require.Equal(t, "incoming", msg["msg_id"])
			require.Equal(t, float64(7), msg["msg_type"])
			media, ok := msg["media"].(map[string]any)
			require.True(t, ok)
			require.Equal(t, "card", media["file_info"])
			messages++
			_, _ = w.Write([]byte(`{"id":"sent"}`))
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
		}
	}))
	defer server.Close()
	s := newMatureFixtureService(nil, nil, false, nil)
	s.tokenURL, s.qqURL = server.URL+"/token", server.URL
	s.SetStatusCardFont(func() ([]byte, error) { return os.ReadFile("../../../image-studio/fonts/HarmonyOS_Sans_SC_Medium.ttf") })
	s.SetChannelStatusProvider(channelStatusProviderFunc(func(context.Context) (*ChannelStatusReport, error) { return report, nil }))
	j := Job{EventType: groupMessageCreate, GroupID: "group", MessageID: "incoming", CreatedAt: time.Now(), TransientReply: true}
	require.NoError(t, s.message(context.Background(), expectRepairDelivery(t, s, c, 2), &j, Event{Content: "/监控"}))
	require.Equal(t, 1, files)
	require.Equal(t, 1, messages)
	f, err := s.statusFont()
	require.NoError(t, err)
	defaultBrand, err := renderStatusCard(report, f, 1, "/监控")
	require.NoError(t, err)
	report.SiteName = "Sub2API"
	configuredDefault, err := renderStatusCard(report, f, 1, "/监控")
	require.NoError(t, err)
	require.True(t, bytes.Equal(defaultBrand, configuredDefault), "unset site name uses the system default")
	report.SiteName = "雪碧兑水"
	branded, err := renderStatusCard(report, f, 1, "/监控")
	require.NoError(t, err)
	require.False(t, bytes.Equal(branded, defaultBrand), "configured site name must change the image")
	for len(report.Groups) <= statusCardRows {
		report.Groups = append(report.Groups, report.Groups[0])
	}
	data, err := renderStatusCard(report, f, 2, "/监控")
	require.NoError(t, err)
	size, err := png.DecodeConfig(bytes.NewReader(data))
	require.NoError(t, err)
	require.Equal(t, cardBodyTop+cardRowHeight+113, size.Height)
	_, err = renderStatusCard(report, f, 3, "/监控")
	require.Error(t, err)
}
