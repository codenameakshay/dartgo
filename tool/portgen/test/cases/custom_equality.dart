class Key {
  final int a;
  final String b;
  Key(this.a, this.b);

  @override
  bool operator ==(Object other) => other is Key && other.a == a && other.b == b;

  @override
  int get hashCode => Object.hash(a, b);
}

int lookup() {
  var m = <Key, int>{};
  m[Key(1, 'a')] = 5;
  var s = <Key>{Key(1, 'a')};
  return (m[Key(1, 'a')] ?? 0) + (s.contains(Key(1, 'a')) ? 1 : 0);
}

bool same(Key x, Key y) => x == y;
