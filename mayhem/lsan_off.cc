// Disable LeakSanitizer at build time (ASan and UBSan stay fully active). Fleet policy: SPEC §6.2 item 15.
// Linked FIRST into every target, so the binary's first compile unit carries DWARF 3 (SPEC §6.2 item 10).
extern "C" int __lsan_is_turned_off() { return 1; }
