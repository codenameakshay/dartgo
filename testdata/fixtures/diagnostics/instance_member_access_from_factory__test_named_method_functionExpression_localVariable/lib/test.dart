class A {
  void foo() {}

  factory A.make() {
    // ignore:unused_local_variable
    var x = () => foo();
    throw 0;
  }
}
