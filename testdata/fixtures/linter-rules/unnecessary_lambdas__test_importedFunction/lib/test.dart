import 'b.dart' as b;

void f() {
  [].where((o) => b.isB(o));
}
