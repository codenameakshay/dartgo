// Reference project model and library graph from the official analyzer.
//
//   dart run bin/project.dart dump <dir> [--sdk=<dart sdk>] [--define=name=value]...
//   dart run bin/project.dart rules
import 'package:dartgo_oracle/project_dump.dart';

void main(List<String> args) => runProject(args);
