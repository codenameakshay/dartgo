class A {
  String buffer = '';

  void foo() {
    buffer = buffer + buffer;
  }
}
