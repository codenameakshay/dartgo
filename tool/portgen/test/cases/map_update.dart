int updateEntry(Map<int, int> table, int key) =>
    table.update(key, (value) => value + 1, ifAbsent: () => 5);
