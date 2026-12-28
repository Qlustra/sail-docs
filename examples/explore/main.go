package main

import (
	"fmt"
	"log"

	"github.com/qlustra/sail"
	"github.com/qlustra/sail/legend"
	"github.com/qlustra/sail/live"
)

type Pipeline struct {
	legend.Legend `sail:"legend" mark:"pipeline"`
	Entries       Entries `sail:"lane" lane:"entries"`
}

type Entries struct {
	legend.Lane
	Stages []Stage `sail:"spot" spot:"multi"`
	Steps  []Step  `sail:"spot" spot:"multi"`
}

type Stage struct {
	legend.Region `sail:"region" family:"stage"`
	Name          legend.Feature `sail:"feature" symbol:"name"`
	Entries       Entries        `sail:"lane" lane:"entries"`
}

type Step struct {
	legend.Landmark `sail:"landmark" family:"step"`
	Name            legend.Feature `sail:"feature" symbol:"name"`
}

type Runnable interface {
	Run(path string) string
}

type SpecialRunnable interface {
	Runnable
	RunSpecial(path string) string
}

type Group interface {
	GroupName() string
}

type StandardTask struct {
	Ran string
}

func (t *StandardTask) Run(path string) string {
	t.Ran = "run:" + path
	return t.Ran
}

type SpecialTask struct {
	Ran string
}

func (t *SpecialTask) Run(path string) string {
	t.Ran = "run:" + path
	return t.Ran
}

func (t *SpecialTask) RunSpecial(path string) string {
	t.Ran = "special:" + path
	return t.Ran
}

type GroupTask struct {
	Label string
	Ran   string
}

func (t *GroupTask) Run(path string) string {
	t.Ran = "run:" + path
	return t.Ran
}

func (t *GroupTask) GroupName() string { return t.Label }

type ReleaseChart struct {
	Build struct {
		Compile SpecialTask `pipeline:"step" name:"compile"`
	} `pipeline:"stage" name:"build"`
	Package StandardTask `pipeline:"step" name:"package"`
	Bundle  GroupTask    `pipeline:"step" name:"bundle"`
}

func run(chart *ReleaseChart) ([]string, error) {
	navigator, err := sail.Compile[Pipeline]()
	if err != nil {
		return nil, err
	}
	model, err := navigator.Build[ReleaseChart]()
	if err != nil {
		return nil, err
	}

	var events []string
	stagePath := live.Select[*Stage]().Encounter(
		func(_ live.Encounter, path string, stage *Stage) (string, error) {
			return path + "/" + stage.Name.Get(), nil
		},
	)

	stepDispatch := live.First(
		live.Select[*Step]().
			Where(live.Not(live.FieldIs[Group]())).
			Field[SpecialRunnable]().
			Encounter(func(_ live.Encounter, path string, step *Step, target SpecialRunnable) (string, error) {
				full := path + "/" + step.Name.Get()
				events = append(events, target.RunSpecial(full))
				return path, nil
			}),
		live.Select[*Step]().
			Where(live.Not(live.FieldIs[Group]())).
			Field[Runnable]().
			Encounter(func(_ live.Encounter, path string, step *Step, target Runnable) (string, error) {
				full := path + "/" + step.Name.Get()
				events = append(events, target.Run(full))
				return path, nil
			}),
		live.Select[*Step]().
			Field[Group]().
			Encounter(func(_ live.Encounter, path string, step *Step, target Group) (string, error) {
				full := path + "/" + step.Name.Get()
				events = append(events, fmt.Sprintf("group:%s (%s)", full, target.GroupName()))
				return path, nil
			}),
	)

	if err := navigator.Explore(model, chart, sail.ChartOrder, "", stagePath, stepDispatch); err != nil {
		return nil, err
	}
	return events, nil
}

func main() {
	chart := &ReleaseChart{
		Bundle: GroupTask{Label: "artifacts"},
	}
	events, err := run(chart)
	if err != nil {
		log.Fatal(err)
	}
	for _, event := range events {
		fmt.Println(event)
	}
	fmt.Printf("live state: compile=%q package=%q bundle=%q\n",
		chart.Build.Compile.Ran, chart.Package.Ran, chart.Bundle.Ran)
}
