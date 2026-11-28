import 'a.dart' as a;
class A {
  final Object f;
  const A(this.f);
}
void f(Object x) {
  switch (x) {
    case A(f: == a.C):
      break;
    default:
      break;
  }
}
