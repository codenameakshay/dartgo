import 'dart:collection';

class C {
  final LinkedHashMap<String, int> a;
  C({LinkedHashMap<String, int>? a})
      : a = a ?? LinkedHashMap<String, int>();
}
