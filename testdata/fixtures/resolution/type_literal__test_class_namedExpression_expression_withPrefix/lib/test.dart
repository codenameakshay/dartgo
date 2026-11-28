import 'a.dart' as a;
void f({required Type t}) {}
void g() {
  f(t: a.C);
}
