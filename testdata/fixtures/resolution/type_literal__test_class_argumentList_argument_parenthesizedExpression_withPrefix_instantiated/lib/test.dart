import 'a.dart' as a;
void f(Type t) {}
void g() {
  f((a.C<int>));
}
