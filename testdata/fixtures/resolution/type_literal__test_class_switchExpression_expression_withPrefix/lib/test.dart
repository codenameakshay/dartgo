import 'a.dart' as a;
int f() {
  return switch (a.C<int>) {
    _ => 0,
  };
}
