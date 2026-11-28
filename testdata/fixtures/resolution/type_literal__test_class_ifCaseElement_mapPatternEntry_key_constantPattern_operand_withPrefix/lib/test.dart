import 'a.dart' as a;
List<int> f(Object x) {
  return [if (x case {a.C: 0}) 0];
}
