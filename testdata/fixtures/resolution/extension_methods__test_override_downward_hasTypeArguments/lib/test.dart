extension E<T> on Set<T> {
  void foo() {}
}

main() {
  E<int>({}).foo();
}
