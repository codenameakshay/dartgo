class A {
  const A();
  foo() {
    return const [?A()];
  }
}
