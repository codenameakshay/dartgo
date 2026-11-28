class A {
  const A();
  foo() {
    return const {0: ?A()};
  }
}
