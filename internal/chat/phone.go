package chat

// Sameway as an app on the person's phone (android/) is the same program
// with less around it. The assistant is told what is not there, so it
// offers what works and says where it is.

const phonePrompt = "\n\nSameway is running on the person's phone or tablet, as an app, not on a computer. Say this phone, never this computer. " +
	"There is no Claude Code, Ollama or other program here to connect, no model on the device, and no speech-to-text: the assistant's model is reached with a key from Anthropic or OpenRouter. " +
	"A recording is added as a file, and written down by hand or on a computer. Do not offer to open it on their phone: it is already there."

// onPhoneAlready is why a setting that puts the workspace on the person's
// own network of devices is not made from a phone, or "" when it may be.
func (s *Service) onPhoneAlready(key, value string) string {
	if !s.OnPhone || value == "" || value == "off" || (key != "tailnet.name" && key != "tailnet.peers") {
		return ""
	}
	return "this Sameway is already on the person's phone, as an app, and the app cannot join Tailscale itself. To have the same workspace on a computer too, run Sameway there; tell them that, and do not try again"
}
