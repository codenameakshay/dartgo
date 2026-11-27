set -e
export PATH=/opt/homebrew/bin:$PATH
cd /tmp/tr && rm -rf /tmp/gen && dart run bin/tr.dart 2>/tmp/tr-todo.txt
R=/Users/codenameakshay/Development/codenameakshay/dartgo
rm -f $R/internal/parser/parser_*.go $R/internal/parser/type_info*.go; cp /tmp/gen/parser/*.go $R/internal/parser/
cp /tmp/gen/diag/diagnostic_g.go $R/internal/parser/diag/diagnostic_g.go
cp /tmp/gen/testlistener/parser_test_listener.go $R/internal/parser/testlistener/
cd $R && gofmt -w internal/parser
