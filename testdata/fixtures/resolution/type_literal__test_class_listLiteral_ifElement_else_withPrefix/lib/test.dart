import 'a.dart' as a;
List<Object> f(bool b) {
  return [if (b) int else a.C];
}
