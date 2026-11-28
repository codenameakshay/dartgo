void foo(void Function(Never) a) {}

main() {
  foo((x) {});
}
