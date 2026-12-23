# Bible Reading Plan

Stay consistent all year with the built-in **365-Day Bible Reading Plan** (`ReadingPlanTool.vue`), featuring daily progress bars, streak tracking, a visual 365-day grid, and one-tap passage loading.

---

## Step-by-Step User Guide

1. **Open Reading Plan**: Go to **Left Drawer → Study Tools → Bible Reading Plan**.
2. **Navigate Days**:
   - Use **Previous Day (`chevron_left`)** / **Next Day (`chevron_right`)**, or type/pick any day `1–365` in the dropdown.
   - Tap **Today (`today`)** to jump straight to today's day-of-year.
   - Tap **Next Unread (`fast_forward`)** to resume right where you left off.
3. **Read Today's Passages**:
   - Tap **Read (`open_in_new`)** on any passage card to open it in the Bible Reader.
   - Or tap **Read All in Verses (`auto_stories`)** to load every passage for the day together in one continuous view.
4. **Track Your Progress & Streak**:
   - Check **Mark Day Complete** when you finish.
   - Watch your completion count (`X / 365 days`), percentage bar, and **Streak badge** update live.
5. **365-Day Overview Grid**:
   - Expand **365-Day Overview (`grid_view`)** to see all 365 days at a glance—completed days highlight in green (`positive`), current day in primary color.
   - Tap any numbered tile to jump to that day.
   - Use **Reset Progress (`restart_alt`)** if you want to start a fresh cycle.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [ReadingPlanTool.vue](../../../frontend/src/components/tools/ReadingPlanTool.vue) (192 lines) |
| **Backend RPCs** | `GetReadingPlan() map[string][]string`, `GetReadingDay(day int) []parser.ReadingPassage` in [go/app.go](../../../go/app.go) |
| **Parser Logic** | [go/internal/parser/reading.go](../../../go/internal/parser/reading.go) converts plan strings into structured passages. |
| **Progress Storage** | Completed day numbers are persisted client-side on the device; streak is computed dynamically from consecutive completed days. |
