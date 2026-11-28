typedef O<T extends Object> = T;
void f(O o) {
  if (o case O(hashCode: var hashCode)) {}
}
