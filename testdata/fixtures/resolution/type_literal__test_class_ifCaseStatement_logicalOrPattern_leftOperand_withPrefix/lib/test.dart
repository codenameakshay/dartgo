import 'a.dart' as a;
void f(Object x) {
  if (x case a.C || int) {}
}
