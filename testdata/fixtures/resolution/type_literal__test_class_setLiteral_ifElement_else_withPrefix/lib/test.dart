import 'a.dart' as a;
Set<Object> f(bool b) {
  return {if (b) int else a.C};
}
