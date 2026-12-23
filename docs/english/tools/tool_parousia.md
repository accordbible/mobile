# Parousia Event Timeline

Explore an interactive chronological timeline of **Parousia** (Second Coming / eschatological) teachings and related biblical passages (`ParousiaView.vue`), synced with the Bible Reader.

---

## Step-by-Step User Guide

1. **Open Parousia**: Available from the study tools / teachings menu or deep links.
2. **Browse the Event Timeline**: Scroll through sequential events displayed with Quasar's `QTimeline` layout—adapting smoothly to narrow phone screens and wide tablet viewports.
3. **Read Scripture in Context**: Tap any cited verse reference to open the full passage in **Area 1** (Bible Reader).

---

## Developer Guide

| Aspect | Implementation |
| :--- | :--- |
| **Component** | [ParousiaView.vue](../../../frontend/src/components/teachings/ParousiaView.vue) (161 lines) |
| **Store Integration** | Registered as `Parousia` in `defaultTabKey` inside [appStore.ts](../../../frontend/src/stores/appStore.ts) |
| **Navigation** | Verse links delegate through `store.openInArea1(...)` / [useBibleEvents.ts](../../../frontend/src/composables/useBibleEvents.ts). |
