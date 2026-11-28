typedef O = Object;

void f(Object o) {
  final O(hashCode: hashCode) = o;
}
