List<int> f(List<int>? x) => [
  if (x != null) ...x,
  if (x case var y?) ...y,
];
