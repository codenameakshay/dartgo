Map<int, int> f(Map<int, int>? x) => {
  if (x != null) ...x,
  if (x case var y?) ...y,
};
