Map<int, int>? get x => null;
Map<int, int> f() => {
  if (x != null) ...x!,
  if (x case var y?) ...y,
};
