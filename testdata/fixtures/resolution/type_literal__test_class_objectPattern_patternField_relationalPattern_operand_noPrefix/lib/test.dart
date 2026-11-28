class C {}
class A {
  final Object f;
  const A(this.f);
}
void f(Object x) {
  switch (x) {
    case A(f: == C):
      break;
    default:
      break;
  }
}
