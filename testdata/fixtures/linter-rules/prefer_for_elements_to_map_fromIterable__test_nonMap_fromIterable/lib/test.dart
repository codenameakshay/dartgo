void f(Iterable<int> i) {
  A.fromIterable(i, key: (e) => e * 2, value: (e) => e + 3);
}

class A<K, V> {
  A.fromIterable(
      Iterable<int> i, {K Function(int)? key, V Function(int)? value});
}
