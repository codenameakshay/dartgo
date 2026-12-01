import 'dart:collection';

void f(LinkedHashMap<String, int>? a) {
  LinkedHashMap<String, int> b;
  b = a ?? LinkedHashMap<String, int>();
}
