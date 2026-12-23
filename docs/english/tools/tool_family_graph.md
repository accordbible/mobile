# Family Tree & Relationship Graphs

Explore biblical genealogies and person-to-person connections with **Family Tree** (`FamilyTool.vue`) and interactive **Relationship Graphs** (`RelationGraph.vue`).

---

## Step-by-Step User Guide

1. **Open Family Tree / Relationships**:
   - **Left Drawer → Search Tools → Relationships**, or tap a person chip inside **Scope Index** or **Bible Characters**.
2. **Pick Any Biblical Person**:
   - Search and select from the virtual-scrolled **Person** dropdown (e.g., `Abraham`, `David`, `Ruth`, `Mary`, `Paul`).
3. **Navigate the Family Tree Card**:
   - **Parents** appear above, the focal person card (with **Spouse / Spouses**) in the center, **Children** below, and expandable **Siblings** underneath.
   - Buttons are color-coded by sex/icon—tap **any relative** to immediately re-center the tree on them!
4. **Cross-Launch Actions**:
   - Tap **Bible Characters (`person`)** to open their full biographical article.
   - Tap **Show All Verses (`auto_stories`)** to read every verse mentioning that person.

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Components** | [FamilyTool.vue](../../../frontend/src/components/tools/FamilyTool.vue) (235 lines), [RelationGraph.vue](../../../frontend/src/components/tools/RelationGraph.vue) (235 lines) |
| **Backend RPCs** | `ListPeople()`, `GetScopePeopleGraph(book, chapter)`, `GetFamilyGraph(personID)`, `GetPeopleRelationships(query)` |
| **Data Structure** | `db.FamilyPerson`, `db.FamilyGraph`, `db.ScopePeopleGraph`, `db.PeopleRelation` in `go/internal/db/`. |
