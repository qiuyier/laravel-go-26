package ticketing

type RoutingPolicy struct {
	defaultTeam string
}

func NewRoutingPolicy(defaultTeam string) RoutingPolicy {
	return RoutingPolicy{defaultTeam: defaultTeam}
}

func (p RoutingPolicy) TeamFor(category string) string {
	if category == "billing" {
		return "billing"
	}

	return p.defaultTeam
}
