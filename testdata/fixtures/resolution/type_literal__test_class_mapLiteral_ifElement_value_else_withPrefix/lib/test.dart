import 'a.dart' as a;
Map<int, Object> f(bool b) {
  return {if (b) 1: a.C else 2: int};
}
