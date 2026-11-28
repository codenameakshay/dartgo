List<int> build(bool flag, List<int> more, List<int>? maybe) {
  return [
    1,
    if (flag) 2 else 3,
    for (var i = 0; i < 3; i++) i * i,
    ...more,
    ...?maybe,
  ];
}

Map<String, int> table(bool flag) => {
  'a': 1,
  if (flag) 'b': 2,
  for (var k in ['c', 'd']) k: 0,
};

Set<int> uniq(List<int> xs) => {for (var x in xs) x + 1, 0};
