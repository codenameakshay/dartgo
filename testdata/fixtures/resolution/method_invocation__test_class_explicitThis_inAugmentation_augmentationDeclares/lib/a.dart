part of 'test.dart';

augment class A {
  void foo() {}

  void f() {
    this.foo();
  }
}
