package robotstxt

import (
	"strings"

	"pocketone.dev/ext/extkit"
)

// Config is the extension's `robots-txt` section in pocketone.yaml, and the shape of a host's per-instance layers
// (pocker's isolate_config, an instance's `extensions.robots-txt`). A value an admin saves in Settings is used over
// all of it; unset keys keep the built-in defaults ([DefaultContentSignal]).
//
//	robots-txt:
//	  content_signal:
//	    user_agents: ["*"]
//	    search: true
//	    ai_input: true
//	    ai_train: false
type Config struct {
	Enabled       *bool               `yaml:"enabled" json:"enabled" doc:"On unless false."`
	ContentSignal ContentSignalConfig `yaml:"content_signal" json:"content_signal" doc:"The Content-Signal line (contentsignals.org): which crawlers it's for and what they may do with your pages. A value saved in Settings → Search engines → robots.txt is used instead."`
}

// ContentSignalConfig is the yaml form of [ContentSignal]: unset keys keep the defaults.
type ContentSignalConfig struct {
	UserAgents []string `yaml:"user_agents" json:"user_agents" doc:"The User-agent lines the Content-Signal line is for. Default [\"*\"], every crawler."`
	Search     *bool    `yaml:"search" json:"search" doc:"May build a search index and show results. Default true; no while the app is kept out of search."`
	AIInput    *bool    `yaml:"ai_input" json:"ai_input" doc:"May use a page in an AI answer (RAG, grounding, AI search). Default true."`
	AITrain    *bool    `yaml:"ai_train" json:"ai_train" doc:"May train or fine-tune AI models. Default false; no while AI training crawlers are blocked."`
}

// Section is the `robots-txt` section of pocketone.yaml.
var Section = extkit.NewSection(Name, Config{}, "The generated /robots.txt: on or off, and its Content-Signal line (user agents, search, ai-input, ai-train). Values saved in Settings → Search engines → robots.txt are used instead.")

// ContentSignal is what the Content-Signal line says, and to whom.
type ContentSignal struct {
	UserAgents []string
	Search     bool
	AIInput    bool
	AITrain    bool
}

// DefaultContentSignal is the built-in line: every crawler may index and use pages in AI answers, not train on them.
var DefaultContentSignal = ContentSignal{UserAgents: []string{"*"}, Search: true, AIInput: true, AITrain: false}

// apply sets what c sets.
func (s ContentSignal) apply(c ContentSignalConfig) ContentSignal {
	if agents := cleanAgents(c.UserAgents); len(agents) > 0 {
		s.UserAgents = agents
	}
	if c.Search != nil {
		s.Search = *c.Search
	}
	if c.AIInput != nil {
		s.AIInput = *c.AIInput
	}
	if c.AITrain != nil {
		s.AITrain = *c.AITrain
	}
	return s
}

// baseSignal is the line before the admin's settings: the defaults, pocketone.yaml, then the host's layers.
func baseSignal(cfg extkit.Config) (ContentSignal, error) {
	s := DefaultContentSignal
	if y, found := Section.Get(); found {
		s = s.apply(y.ContentSignal)
	}
	var layered Config
	if err := cfg.Decode(&layered); err != nil {
		return s, err
	}
	return s.apply(layered.ContentSignal), nil
}

// value is the line's value: `search=yes, ai-input=yes, ai-train=no`.
func (s ContentSignal) value() string {
	yn := func(ok bool) string {
		if ok {
			return "yes"
		}
		return "no"
	}
	return "search=" + yn(s.Search) + ", ai-input=" + yn(s.AIInput) + ", ai-train=" + yn(s.AITrain)
}

// cleanAgents trims each agent, collapses inner spaces, and drops empty and repeated ones.
func cleanAgents(in []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, a := range in {
		a = strings.Join(strings.Fields(a), " ")
		if a != "" && !seen[a] {
			seen[a] = true
			out = append(out, a)
		}
	}
	return out
}
