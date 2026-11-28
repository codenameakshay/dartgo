import 'a.dart' as a;
void f(Object x) {
  switch (x) {
    case _ when a.C:
      break;
  }
}
