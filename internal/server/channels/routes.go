package channels

import "github.com/tristanlawrenceguy/sameway/internal/web"

// Routes are the channels' addresses, which the server adds to its one
// route table (server/routes.go). The three Twilio posts to are open to
// the internet and taken only with Twilio's signature.
var Routes = []web.Route[*Service]{
	{Pattern: "GET /telegram", Handle: (*Service).telegramPage, Access: web.Owner},
	{Pattern: "POST /telegram/connect", Handle: (*Service).telegramConnect, Access: web.Owner, Persons: "a bot's token is its owner's secret, pasted by them", Reach: web.Outward},
	{Pattern: "POST /telegram/off", Handle: (*Service).telegramOff, Access: web.Owner, Persons: "the same", Reach: web.Inward},
	{Pattern: "GET /calls", Handle: (*Service).callsPage, Access: web.Owner},
	{Pattern: "POST /calls/connect", Handle: (*Service).callsConnect, Access: web.Owner, Persons: "a Twilio account's token is its owner's secret, pasted by them", Reach: web.Outward},
	{Pattern: "POST /calls/off", Handle: (*Service).callsOff, Access: web.Owner, Persons: "the same", Reach: web.Inward},
	{Pattern: VoicePost, Handle: (*Service).voice, Access: web.People, Public: true, Persons: "a phone call, taken only with Twilio's signature; what the caller asks for waits for the owner's yes", Reach: web.Inward},
	{Pattern: PhoneAskPost, Handle: (*Service).phoneAsk, Access: web.People, Public: true, Persons: "a call the owner had Sameway make, taken only with Twilio's signature: what was answered is told to the owner", Reach: web.Inward},
	{Pattern: TextsPost, Handle: (*Service).text, Access: web.People, Public: true, Persons: "a text message, taken only with Twilio's signature; what its sender asks for waits for the owner's yes", Reach: web.Inward},
}
