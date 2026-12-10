package player

import (
	"log"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"

	"github.com/ClasherGeek77/spotigo/internal/config"
	"github.com/ClasherGeek77/spotigo/internal/useragent"
)

// spoofer applies the spoofed user agent to every page Chrome creates.
type spoofer struct {
	browser *rod.Browser
	cfg     config.Config
}

// spoofEveryPage applies the user agent to the pages that exist now and to every page created later.
func spoofEveryPage(browser *rod.Browser, cfg config.Config) error {
	err := proto.TargetSetDiscoverTargets{Discover: true}.Call(browser)
	if err != nil {
		return err
	}
	current := spoofer{browser: browser, cfg: cfg}
	wait := browser.EachEvent(current.onTargetCreated)
	go wait()
	pages, err := browser.Pages()
	if err != nil {
		return err
	}
	for _, page := range pages {
		current.apply(page.TargetID)
	}
	return nil
}

func (current spoofer) onTargetCreated(event *proto.TargetTargetCreated) {
	if event.TargetInfo.Type != proto.TargetTargetInfoTypePage {
		return
	}
	current.apply(event.TargetInfo.TargetID)
}

func (current spoofer) apply(targetID proto.TargetTargetID) {
	applyUserAgent(current.browser, targetID, current.cfg)
}

func applyUserAgent(browser *rod.Browser, targetID proto.TargetTargetID, cfg config.Config) {
	page, err := browser.PageFromTarget(targetID)
	if err != nil {
		return
	}
	err = page.SetUserAgent(useragent.Override(cfg))
	if err != nil {
		log.Printf("could not set user agent: %v", err)
	}
}
