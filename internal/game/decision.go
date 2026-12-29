package game

import "strings"

// Only speaking aloud changes the other player's view before commitment.
// In particular, it invalidates an owner's stale confirmation target.
func (s *screen) decision() {
	g, i := s.g, s.Seat
	p := g.Story.Deliberate(g.Node, i, g.Facts)
	s.describe(p.Title, p.Text, "Примерьте решение. У вас будет возможность передумать.")
	s.Private, s.Waiting, s.Thought = true, p.Waiting, ""
	if p.Waiting {
		s.Goal = "Можно попросить вслух или промолчать. Ждать ответа на просьбу не нужно."
		if len(p.Options) == 0 {
			s.Goal = "Вашу просьбу услышали."
		}
	} else if g.Story.Draft[i] != "" {
		s.Goal = "Последнее слово за вами."
	}
	for _, o := range p.Options {
		s.push("story."+o.ID, o.Label, o.Hint, panel, !strings.HasPrefix(o.ID, "ask."), func() error {
			if err := g.Story.DeliberateAct(g.Node, i, o.ID, g.Facts); err != nil {
				return err
			}
			if g.Story.Done(g.Node) {
				g.afterStory()
			}
			return nil
		})
	}
}
