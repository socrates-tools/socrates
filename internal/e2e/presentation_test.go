package e2e_test

import (
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"strconv"
	"strings"
	"testing"
)

const focused = `(() => {
  const held = document.activeElement;
  if (!held || held === document.body) return { tag: '', name: '', className: '' };
  const label = held.closest('label');
  const name = held.getAttribute('aria-label') || held.label || (label ? label.textContent.trim() : '') || held.textContent.trim();
  return { tag: held.tagName, name, className: String(held.className) };
})()`

type reached struct {
	Tag       string `json:"tag"`
	Name      string `json:"name"`
	ClassName string `json:"className"`
}

func TestADecisionCanBeAnsweredWithoutAPointer(t *testing.T) {
	t.Parallel()
	_, page := read(t, twoDecisionDocument)

	seen := map[string]bool{}
	for range 40 {
		page.do(chromedp.KeyEvent(kb.Tab))

		var held reached
		page.evaluate(focused, &held)
		if held.Tag == "" {
			continue
		}
		for _, named := range strings.Fields(held.ClassName) {
			seen[named] = true
			if strings.TrimSpace(held.Name) == "" {
				t.Errorf("the %s reached by keyboard carries no name a reader could hear", named)
			}
		}
	}

	for _, wanted := range []string{"choice", "words-field", "message-field", "send", "finish"} {
		if !seen[wanted] {
			t.Errorf("the %s cannot be reached by keyboard alone", wanted)
		}
	}

	page.do(chromedp.Focus(chromedp.CSS(within("c-1", ".choice"))), chromedp.KeyEvent(" "))

	var ticked bool
	page.evaluate(`document.querySelector('.decision[data-decision="c-1"] .choice').checked`, &ticked)
	if !ticked {
		t.Error("an option focused by keyboard cannot be chosen by keyboard")
	}
}

func TestRenderingNeedsNoNetwork(t *testing.T) {
	t.Parallel()
	held := standing(t)
	address := held.serve(twoDecisionDocument)

	page := opening(t, address, chromedp.Flag("host-resolver-rules", "MAP * ~NOTFOUND, EXCLUDE 127.0.0.1"))

	page.waitFor(`document.fonts.status === 'loaded'`)
	page.waitFor(aCodeBlockIsHighlighted)

	var read struct {
		Face      bool `json:"face"`
		Display   bool `json:"display"`
		Mono      bool `json:"mono"`
		Diff      bool `json:"diff"`
		Highlight int  `json:"highlight"`
	}
	page.evaluate(`({
  face: document.fonts.check('16px "Manrope"'),
  display: document.fonts.check('40px "Cinzel"'),
  mono: document.fonts.check('16px "JetBrains Mono"'),
  diff: Array.from(document.querySelectorAll('ui-diff-block')).some((block) => block.drawnHunks.some((hunk) => hunk.rows.some((row) => row.right.kind === 'added'))),
  highlight: Array.from(document.querySelectorAll('ui-code-block')).filter((block) => block.highlighted).length,
})`, &read)

	if !read.Face || !read.Display || !read.Mono {
		t.Errorf("with no name resolution the fonts did not render: %+v", read)
	}
	if !read.Diff {
		t.Error("with no name resolution the diff did not render")
	}
	if read.Highlight == 0 {
		t.Error("with no name resolution the highlighting did not render")
	}

	nothingLeftTheMachine(t, address, page.requests.all())
}

const contrastFloor = 4.5

var measuringTheContrast = `(() => {
  const parse = (colour) => {
    const held = colour.match(/[\d.]+/g);
    if (!held) return null;
    const [r, g, b, a] = held.map(Number);
    return { r, g, b, a: a === undefined ? 1 : a };
  };
  const luminance = ({ r, g, b }) => {
    const channel = (held) => {
      const scaled = held / 255;
      return scaled <= 0.03928 ? scaled / 12.92 : Math.pow((scaled + 0.055) / 1.055, 2.4);
    };
    return 0.2126 * channel(r) + 0.7152 * channel(g) + 0.0722 * channel(b);
  };
  const ratio = (one, other) => {
    const first = luminance(one);
    const second = luminance(other);
    return (Math.max(first, second) + 0.05) / (Math.min(first, second) + 0.05);
  };
  const behind = (element) => {
    for (let held = element; held; held = held.parentElement) {
      const colour = parse(getComputedStyle(held).backgroundColor);
      if (colour && colour.a === 1) return colour;
    }
    const root = parse(getComputedStyle(document.documentElement).backgroundColor);
    return root && root.a === 1 ? root : { r: 255, g: 255, b: 255, a: 1 };
  };
  const named = (element) => element.tagName + '.' + String(element.className);

  const failing = [];
  let measured = 0;
  const asPainted = (token) => {
    const probe = document.createElement('span');
    probe.style.color = 'var(' + token + ')';
    document.body.append(probe);
    const colour = getComputedStyle(probe).color;
    probe.remove();
    return colour;
  };
  const weigh = (element, colour, what, over) => {
    const painted = parse(colour);
    if (!painted || painted.a < 1) return;
    measured += 1;
    const held = ratio(painted, over ? parse(over) : behind(element));
    if (held < ` + strconv.FormatFloat(contrastFloor, 'f', -1, 64) + `) {
      failing.push(named(element) + what + ' at ' + held.toFixed(2));
    }
  };

  for (const element of document.querySelectorAll('body *')) {
    if (element.namespaceURI !== 'http://www.w3.org/1999/xhtml') continue;
    const style = getComputedStyle(element);
    if (style.display === 'none' || style.visibility === 'hidden') continue;

    const owns = Array.from(element.childNodes).some((node) => node.nodeType === 3 && node.textContent.trim());
    if (owns) weigh(element, style.color, '');
    if (element.matches('input:not([type="radio"]):not([type="checkbox"])')) {
      weigh(element, getComputedStyle(element, '::placeholder').color, ' placeholder');
    }
    if (element.matches('ui-field[placeholder]:not([placeholder=""])')) {
      weigh(element, asPainted('--fg-placeholder'), ' placeholder', asPainted('--surface-card'));
    }
  }
  return { failing, measured };
})()`

type weighed struct {
	Failing  []string `json:"failing"`
	Measured int      `json:"measured"`
}

const aCodeBlockIsHighlighted = `Array.from(document.querySelectorAll('ui-code-block')).some((block) => block.highlighted)`
