class A {
  A(int f(int i));
}
class B extends A {
  B(int f(int i)) : super(f);
}
