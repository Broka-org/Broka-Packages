# Third-party notices

The [MIT license](LICENSE) applies to original Broka code, documentation and artwork.
The following components retain their own licenses.

* The [Go toolchain and dependency notices](docs/licenses/) accompany the binaries. [go.mod](go.mod) and [go.sum](go.sum) specify module versions and integrity checks. Run `go version -m bin/convert` or the equivalent for a service to inspect its modules.
* [GoLua](docs/licenses/github.com_arnodel_golua.txt) supplies the Lua runtime under the MIT license.
* The converter links the unmodified [Go MySQL driver](https://github.com/go-sql-driver/mysql) distributed under the [MPL 2.0](docs/licenses/github.com_go-sql-driver_mysql.txt). Its source is available at [v1.11.0](https://github.com/go-sql-driver/mysql/tree/v1.11.0) and via `go mod download github.com/go-sql-driver/mysql@v1.11.0`. The library's covered files remain under the MPL.
* The [Vazirmatn typeface](https://github.com/Broka-org/Broka-Packages/blob/main/styles/modern/vazirmatn-license.txt) and [Lucide icon subset](web/static/Lucide-LICENSE.txt) ship with their licenses. See [asset credits](docs/credits.md).
* Go's embedded zoneinfo uses the [IANA time zone database](https://www.iana.org/time-zones). Solar Hijri conversion uses the equinox break periods described in K. M. Borkowski, [The Persian calendar for 3000 years](https://www.astro.uni.torun.pl/~kb/Papers/EMP/PersianC-EMP.htm).

PostgreSQL, MariaDB, Docker, optional providers, plugins and external products mentioned in the guides are separately distributed. Their marks belong to their respective owners.

* The native game runtime uses [notnil/chess](docs/licenses/github.com_notnil_chess.txt) for chess rules. The optional science package includes its own KaTeX license.
