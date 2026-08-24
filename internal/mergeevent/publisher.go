package mergeevent

type Publisher struct { events []string }
func New() *Publisher { return &Publisher{} }
func (p *Publisher) Publish(source, target string) { p.events = append(p.events, source+"->"+target) }
func (p *Publisher) Count() int { return len(p.events) }
