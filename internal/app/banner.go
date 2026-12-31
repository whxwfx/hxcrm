package app

import (
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"time"

	"github.com/whxwfx/hxgoai-scaffold/config"
)

const (
	bannerHideCursor = "\033[?25l"
	bannerShowCursor = "\033[?25h"
	bannerReset      = "\033[0m"
	bannerCyan       = "\033[36m"
	bannerGreen      = "\033[32m"
	bannerDim        = "\033[2m"
)

var readyLogo = []string{
	`  _   _ __  __  ____  ___    _    ___ `,
	` | | | |\ \/ / / ___|| _ \  / \  |_ _|`,
	` | |_| | \  / | |  _ | | | |/ _ \  | | `,
	` |  _  | /  \ | |_| || |_| / ___ \ | | `,
	` |_| |_|/_/\_\ \____||____/_/   \_\___|`,
}

type readyBanner struct {
	Out         io.Writer
	Listen      string
	HealthURL   string
	MetricsAddr string
	Animate     bool
	Color       bool
	Delay       time.Duration
}

func announceReady(cfg *config.Config) {
	listen, health := readyEndpoints(cfg)
	metricsAddr := ""
	if cfg != nil {
		metricsAddr, _ = metricsListen(cfg.GetMetricsConfig())
	}
	playReadyBanner(readyBanner{
		Out: os.Stdout, Listen: listen, HealthURL: health, MetricsAddr: metricsAddr,
		Animate: stdoutIsTerminal(), Color: stdoutColor(), Delay: 45 * time.Millisecond,
	})
}

func playReadyBanner(b readyBanner) {
	if b.Out == nil {
		return
	}
	if b.Animate {
		fmt.Fprint(b.Out, bannerHideCursor)
		defer fmt.Fprint(b.Out, bannerShowCursor)
		for i := 1; i <= 10; i++ {
			fmt.Fprintf(b.Out, "\r  %s  组件已就绪  %s", readyBar(i), paint(b.Color, bannerDim, "开始服务"))
			sleepBanner(b.Delay)
		}
		fmt.Fprint(b.Out, "\r\033[K")
		for _, line := range readyLogo {
			fmt.Fprintln(b.Out, paint(b.Color, bannerCyan, line))
			sleepBanner(b.Delay)
		}
	} else {
		for _, line := range readyLogo {
			fmt.Fprintln(b.Out, line)
		}
	}
	fmt.Fprintln(b.Out, paint(b.Color, bannerGreen, "  全部组件已就绪，开始服务"))
	fmt.Fprintf(b.Out, "  监听  %s\n", b.Listen)
	fmt.Fprintf(b.Out, "  存活  %s\n", b.HealthURL)
	if b.MetricsAddr != "" {
		fmt.Fprintf(b.Out, "  指标  %s\n", b.MetricsAddr)
	}
}

func readyBar(filled int) string {
	if filled < 0 {
		filled = 0
	}
	if filled > 10 {
		filled = 10
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", 10-filled)
}

func paint(color bool, code, text string) string {
	if !color {
		return text
	}
	return code + text + bannerReset
}

func sleepBanner(d time.Duration) {
	if d > 0 {
		time.Sleep(d)
	}
}

func readyEndpoints(cfg *config.Config) (listen, health string) {
	listen = ":8080"
	if cfg != nil && cfg.GetServerConfig() != nil {
		listen = cfg.GetServerConfig().Addr()
	}
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return listen, "http://127.0.0.1:8080/healthz"
	}
	if host == "" {
		host = "127.0.0.1"
	}
	return listen, "http://" + net.JoinHostPort(host, port) + "/healthz"
}

func stdoutIsTerminal() bool {
	info, err := os.Stdout.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func stdoutColor() bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	return stdoutIsTerminal()
}
