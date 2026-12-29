package game

import "seventhbell/internal/story"

// Only the owner sees the cursor. The tray is a close-up, so picking an
// impression can never leave footprints on the shared floor afterwards.
func (s *screen) tray(tokens []int, prefix string) map[string]Point {
	g, i := s.g, s.Seat
	w := s.World
	s.Private, s.Partner, s.Thought = true, "", ""
	w["keepsake"] = either(g.yi(), 1, 2)
	w["doneToken"] = either(g.Story.Keeps[i].Done, 1, 0)
	w["focusToken"] = g.Story.FocusToken(i)
	w["markToken"] = g.Story.Keeps[i].Chosen
	points := map[string]Point{}
	for j, n := range tokens {
		w["token"+num(j)] = n
		points[prefix+num(n)] = [5]Point{cell(2, 4), cell(4, 4), cell(6, 4), cell(8, 4), cell(5, 6)}[j]
	}
	return points
}

func (s *screen) impressions(page story.Page) {
	g, i := s.g, s.Seat
	points := s.tray(g.Story.Tokens(i), "look.")
	s.describe(page.Title, page.Text, "Рассмотрите оттиски. Ваша метка видна только вам.")
	s.Waiting = page.Waiting
	switch k := g.Story.Keeps[i]; {
	case k.Done:
		s.Goal = "Ваше дело решено."
	case k.Pending != "":
		s.Goal = "После подтверждения выбрать другое дело уже нельзя."
	case k.Focus > 0:
		s.Goal = "Выберите, как поступить. Сначала можно посмотреть цену."
	}
	for _, o := range page.Options {
		p, ok := points[o.ID]
		if !ok {
			p = panel
		}
		s.push("keep."+o.ID, o.Label, o.Hint, p, true, func() error {
			return g.Story.ActToken(i, o.ID, g.Facts)
		})
	}
}
