import 'a.dart' as a;
Map<Object, int> f(bool b) {
  return {if (b) a.C: 1 else int: 2};
}
