import 'a.dart' as a;
int f(Object x) {
  return switch (x) {
    {a.C: 0} => 0,
    _ => 1,
  };
}
