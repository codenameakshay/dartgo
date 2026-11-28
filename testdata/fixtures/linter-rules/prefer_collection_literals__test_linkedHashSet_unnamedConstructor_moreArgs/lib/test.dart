import 'dart:collection';
void f() {
  LinkedHashSet(equals: (a, b) => false, hashCode: (o) => 13)
    ..addAll({});
}
