bool f<T>(T list) =>
  list is List<int> && list.indexOf(1) < 0;
