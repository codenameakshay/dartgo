List<int>? get x => null;
List<int> f() => [
  if (x != null) ...x!,
  if (x case var y?) ...y,
];
