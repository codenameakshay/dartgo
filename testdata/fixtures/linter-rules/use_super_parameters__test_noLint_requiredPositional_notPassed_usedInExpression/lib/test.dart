class A {
  A(String x);
}
class B extends A {
  B(Object x) : super(x.toString());
}
