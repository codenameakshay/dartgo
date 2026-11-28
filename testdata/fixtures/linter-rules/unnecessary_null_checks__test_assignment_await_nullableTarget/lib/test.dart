Future<void> f(int? p, int? i, Future<int?> future) async {
  i = await future!;
}
