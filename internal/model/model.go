package model

type NodeKind string

const (
	KindCommand NodeKind = "command"
	KindEvent   NodeKind = "event"
	KindQuery   NodeKind = "query"
	KindActor   NodeKind = "actor"
	KindFlow    NodeKind = "flow"
)

type EdgeKind string

const (
	EdgeProduces EdgeKind = "produces"
	EdgeTriggers EdgeKind = "triggers"
	EdgeProjects EdgeKind = "projects"
	EdgeSubmits  EdgeKind = "submits"
	EdgeObserves EdgeKind = "observes"
)

type ServiceKind string

const (
	Aggregate  ServiceKind = "aggregate"
	Saga       ServiceKind = "saga"
	Policy     ServiceKind = "policy"
	Projection ServiceKind = "projection"
	Gateway    ServiceKind = "gateway"
	External   ServiceKind = "external"
	FlowKind   ServiceKind = "flow"
)

type VariantKind string

const (
	HappyPath    VariantKind = "happy-path"
	Exception    VariantKind = "exception"
	Compensation VariantKind = "compensation"
	Alternative  VariantKind = "alternative"
)

type StepKind string

const (
	CommandDispatched StepKind = "command-dispatched"
	CommandRejected   StepKind = "command-rejected"
	EventRecorded     StepKind = "event-recorded"
	QueryAsked        StepKind = "query-asked"
)

type System struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Title   string `json:"title"`
	Tagline string `json:"tagline"`
	Summary string `json:"summary"`
}

type Team struct {
	ID      string `yaml:"id" json:"id"`
	Name    string `yaml:"name" json:"name"`
	Summary string `yaml:"summary" json:"summary"`
}

type Group struct {
	ID      string `yaml:"id" json:"id"`
	Name    string `yaml:"name" json:"name"`
	Summary string `yaml:"summary" json:"summary"`
	Team    string `yaml:"team" json:"team"`
}

type Context struct {
	ID      string `yaml:"id" json:"id"`
	Group   string `yaml:"group" json:"group"`
	Team    string `yaml:"team,omitempty" json:"team,omitempty"`
	Ring    int    `yaml:"ring" json:"ring"`
	Summary string `yaml:"-" json:"summary"`
}

type Ref struct {
	Kind NodeKind `json:"kind"`
	ID   string   `json:"id"`
}

type Edge struct {
	Kind EdgeKind `json:"kind"`
	From Ref      `json:"from"`
	To   Ref      `json:"to"`
	Via  string   `json:"via"`
	Why  string   `json:"why"`
}

type Service struct {
	ID      string      `json:"id"`
	Context string      `json:"context"`
	Kind    ServiceKind `json:"kind"`
	Summary string      `json:"summary"`
	Entity  string      `json:"entity,omitempty"`
	Store   string      `json:"store,omitempty"`
	Actors  []string    `json:"actors,omitempty"`
}

type Actor struct {
	ID       string   `json:"id"`
	Services []string `json:"services"`
}

type Message struct {
	Kind    NodeKind `json:"kind"`
	ID      string   `json:"id"`
	Title   string   `json:"title,omitempty"`
	Summary string   `json:"summary"`
	Owner   string   `json:"owner"`
	Users   []string `json:"users,omitempty"`
}

type Decision struct {
	Command   string   `json:"command"`
	Events    []string `json:"events,omitempty"`
	Rejection string   `json:"rejection,omitempty"`
	Happy     bool     `json:"happy"`
	Scenario  string   `json:"scenario"`
}

type Trigger struct {
	Observed   string      `json:"observed"`
	Recorded   []string    `json:"recorded,omitempty"`
	Dispatched []string    `json:"dispatched,omitempty"`
	Consulted  []string    `json:"consulted,omitempty"`
	Kind       VariantKind `json:"kind"`
	Scenario   string      `json:"scenario"`
}

type Transition struct {
	From    string `json:"from"`
	Command string `json:"command"`
	Event   string `json:"event"`
	To      string `json:"to"`
}

type Lifecycle struct {
	Service     string       `json:"service"`
	Initial     string       `json:"initial"`
	States      []string     `json:"states"`
	Transitions []Transition `json:"transitions"`
}

type Step struct {
	Kind      StepKind `json:"kind"`
	Message   string   `json:"message"`
	Rejection string   `json:"rejection,omitempty"`
	By        []string `json:"by,omitempty"`
}

type Variant struct {
	Name  string      `json:"name"`
	Kind  VariantKind `json:"kind"`
	Steps []Step      `json:"steps"`
}

type Flow struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Summary  string    `json:"summary"`
	Variants []Variant `json:"variants"`
}

type Model struct {
	System     System      `json:"system"`
	Teams      []Team      `json:"teams"`
	Groups     []Group     `json:"groups"`
	Contexts   []Context   `json:"contexts"`
	Services   []Service   `json:"services"`
	Actors     []Actor     `json:"actors"`
	Messages   []Message   `json:"messages"`
	Decisions  []Decision  `json:"decisions"`
	Triggers   []Trigger   `json:"triggers"`
	Lifecycles []Lifecycle `json:"lifecycles"`
	Edges      []Edge      `json:"edges"`
	Flows      []Flow      `json:"flows"`
}
