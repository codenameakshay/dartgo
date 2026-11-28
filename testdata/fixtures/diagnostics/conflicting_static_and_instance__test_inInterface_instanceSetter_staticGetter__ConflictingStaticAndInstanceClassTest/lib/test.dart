class A {
  set foo(_) {}
}
abstract class B implements A {
  static int get foo => 0;
}
