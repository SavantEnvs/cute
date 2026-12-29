// Leak detection off at build time (ASan/UBSan stay on). Linked into every fuzz binary.
extern "C" int __lsan_is_turned_off() { return 1; }
