import 'a.dart' as a;
void f(bool b) {
  for (a.C; b; ) {
    break;
  }
}
