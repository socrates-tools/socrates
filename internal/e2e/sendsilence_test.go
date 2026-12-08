package e2e_test

func (r *reader) stateSays() string {
	r.t.Helper()

	var said string
	r.evaluate(`document.querySelector('.state').textContent`, &said)
	return said
}

func (r *reader) stateTone() string {
	r.t.Helper()

	var tone string
	r.evaluate(`document.querySelector('.state').dataset.tone`, &tone)
	return tone
}

const theSendWentThrough = `document.querySelector('.send').disabled === true && !document.querySelector('.receipt').hidden`
