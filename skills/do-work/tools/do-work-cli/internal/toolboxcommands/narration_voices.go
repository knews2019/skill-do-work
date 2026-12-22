package toolboxcommands

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// The installed kokoro-js wrapper exposes the English voices only. Keep the
// rest of the model's voice files visible for comparison, never for selection.
var kokoroLanguages = []struct {
	language, ids string
	available     bool
}{
	{"American English", "af_alloy af_aoede af_bella af_heart af_jessica af_kore af_nicole af_nova af_river af_sarah af_sky am_adam am_echo am_eric am_fenrir am_liam am_michael am_onyx am_puck am_santa", true},
	{"British English", "bf_alice bf_emma bf_isabella bf_lily bm_daniel bm_fable bm_george bm_lewis", true},
	{"Hindi", "hf_alpha hf_beta hm_omega hm_psi", false},
	{"French", "ff_siwis", false},
	{"Italian", "if_sara im_nicola", false},
	{"Japanese", "jf_alpha jf_gongitsune jf_nezumi jf_tebukuro jm_kumo", false},
	{"Mandarin Chinese", "zf_xiaobei zf_xiaoni zf_xiaoxiao zf_xiaoyi zm_yunjian zm_yunxi zm_yunxia zm_yunyang", false},
	{"Brazilian Portuguese", "pf_dora pm_alex pm_santa", false},
	{"Spanish", "ef_dora em_alex em_santa", false},
}

// Auditioned at 2x. Keep this independent of historical player filenames.
var allowedNarrationVoices = map[string]bool{
	"af_alloy": true, "af_heart": true, "af_kore": true, "af_sarah": true,
	"am_echo": true, "am_michael": true, "am_onyx": true, "am_puck": true,
	"bf_isabella": true, "bm_fable": true,
}

func narrationVoiceLabel(id string) string {
	_, name, _ := strings.Cut(id, "_")
	if name == "" {
		return id
	}
	return strings.ToUpper(name[:1]) + name[1:] + " (" + id + ")"
}

// A favorites list can narrow the pool without making a model file eligible
// or weighting a voice twice. Refuse an invalid preference before synthesis.
func narrationCatalog() ([]resultmodel.NarrationVoice, []string, error) {
	selected := map[string]bool{}
	if value := strings.TrimSpace(os.Getenv("DO_WORK_NARRATION_VOICES")); value != "" {
		for _, field := range strings.Split(value, ",") {
			id := strings.TrimSpace(field)
			if !allowedNarrationVoices[id] {
				return nil, nil, fmt.Errorf("DO_WORK_NARRATION_VOICES contains an invalid voice %q. Choose from narrate --list-voices", id)
			}
			selected[id] = true
		}
	}
	var catalog []resultmodel.NarrationVoice
	var pool []string
	for _, group := range kokoroLanguages {
		for _, id := range strings.Fields(group.ids) {
			allowed := group.available && allowedNarrationVoices[id]
			active := allowed && (len(selected) == 0 || selected[id])
			if active {
				pool = append(pool, id)
			}
			catalog = append(catalog, resultmodel.NarrationVoice{ID: id, Language: group.language, Available: group.available, Allowed: allowed, Active: active})
		}
	}
	if len(pool) == 0 {
		return nil, nil, fmt.Errorf("no allowed narration voices")
	}
	return catalog, pool, nil
}

func chooseNarrationVoice() (string, error) {
	_, pool, err := narrationCatalog()
	if err != nil {
		return "", err
	}
	return pool[rand.IntN(len(pool))], nil
}

func listNarrationVoices() resultmodel.CommandResult {
	catalog, pool, err := narrationCatalog()
	if err != nil {
		return narrationFailure(err.Error())
	}
	var out strings.Builder
	fmt.Fprintf(&out, "Random selection from %s\n\n", strings.Join(pool, ", "))
	for _, voice := range catalog {
		status := "model file only"
		switch {
		case voice.Active:
			status = "active"
		case voice.Allowed:
			status = "allowed"
		case voice.Available:
			status = "outside rotation"
		}
		fmt.Fprintf(&out, "%-18s %-22s %s\n", voice.ID, voice.Language, status)
	}
	summary := out.String()
	return resultmodel.CommandResult{Outcome: resultmodel.OutcomeSuccess, NarrationVoices: catalog, ExactTextOutput: &summary}
}
