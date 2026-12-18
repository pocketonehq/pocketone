Source: https://pocketbase.io/jsvm/interfaces/dbx.Rows.html

# Interface Rows

Rows enhances sql.Rows by providing additional data query methods. Rows can be obtained by calling Query.Rows(). It is mainly used to populate data row by row.

**Hierarchy**

- [_saPkVRE](https://pocketbase.io/jsvm/types/dbx._saPkVRE.html)

  - Rows

## Methods

### close

```ts
close(): void
```

Close closes the [Rows], preventing further enumeration. If [Rows.Next] is called and returns false and there are no further result sets, the [Rows] are closed automatically and it will suffice to check the result of [Rows.Err]. Close is idempotent and does not affect the result of [Rows.Err].

**Returns void**

### columnTypes

```ts
columnTypes(): ColumnType[]
```

ColumnTypes returns column information such as column type, length, and nullable. Some information may not be available from some drivers.

**Returns ColumnType[]**

### columns

```ts
columns(): string[]
```

Columns returns the column names. Columns returns an error if the rows are closed.

**Returns string[]**

### err

```ts
err(): void
```

Err returns the error, if any, that was encountered during iteration. Err may be called after an explicit or implicit [Rows.Close].

**Returns void**

### next

```ts
next(): boolean
```

Next prepares the next result row for reading with the [Rows.Scan] method. It returns true on success, or false if there is no next result row or an error happened while preparing it. [Rows.Err] should be consulted to distinguish between the two cases.

Every call to [Rows.Scan], even the first one, must be preceded by a call to [Rows.Next].

**Returns boolean**

### nextResultSet

```ts
nextResultSet(): boolean
```

NextResultSet prepares the next result set for reading. It reports whether there is further result sets, or false if there is no further result set or if there is an error advancing to it. The [Rows.Err] method should be consulted to distinguish between the two cases.

After calling NextResultSet, the [Rows.Next] method should always be called before scanning. If there are further result sets they may not have rows in the result set.

**Returns boolean**

### scan

```ts
scan(...dest): void
```

Scan copies the columns in the current row into the values pointed at by dest. The number of values in dest must be the same as the number of columns in [Rows].

Scan converts columns read from the database into the following common Go types and special types provided by the sql package:

```
 *string
 *[]byte
 *int, *int8, *int16, *int32, *int64
 *uint, *uint8, *uint16, *uint32, *uint64
 *bool
 *float32, *float64
 *any
 *RawBytes
 *Rows (cursor value)
 *time.Time
 *uuid.UUID
 any type implementing Scanner (see Scanner docs)
```

In the most simple case, if the type of the value from the source column is an integer, bool or string type T and dest is of type *T, Scan simply assigns the value through the pointer.

Scan also converts between string and numeric types, as long as no information would be lost. While Scan stringifies all numbers scanned from numeric database columns into *string, scans into numeric types are checked for overflow. For example, a float64 with value 300 or a string with value "300" can scan into a uint16, but not into a uint8, though float64(255) or "255" can scan into a uint8. One exception is that scans of some float64 numbers to strings may lose information when stringifying. In general, scan floating point columns into *float64.

If a dest argument has type *[]byte, Scan saves in that argument a copy of the corresponding data. The copy is owned by the caller and can be modified and held indefinitely. The copy can be avoided by using an argument of type [*RawBytes] instead; see the documentation for [RawBytes] for restrictions on its use.

If an argument has type *any, Scan copies the value provided by the underlying driver without conversion. When scanning from a source value of type []byte to *interface{}, a copy of the slice is made and the caller owns the result.

Source values of type [time.Time] may be scanned into values of type *time.Time, *interface{}, *string, or *[]byte. When converting to the latter two, [time.RFC3339Nano] is used.

Source values of type string and byte may be scanned into values of type [*uuid.UUID]. The source may contain the string representation of a UUID, or a 16-byte []byte.

Source values of type bool may be scanned into types *bool, *interface{}, *string, *[]byte, or [*RawBytes].

For scanning into *bool, the source may be true, false, 1, 0, or string inputs parseable by [strconv.ParseBool].

Scan can also convert a cursor returned from a query, such as "select cursor(select * from my_table) from dual", into a [*Rows] value that can itself be scanned from. The parent select query will close any cursor [*Rows] if the parent [*Rows] is closed.

If any of the first arguments implementing [Scanner] returns an error, that error will be wrapped in the returned error.

**Parameters**

- `Rest ...dest: any[]`

**Returns void**

### scanMap

```ts
scanMap(a): void
```

ScanMap populates the current row of data into a NullStringMap. Note that the NullStringMap must not be nil, or it will panic. The NullStringMap will be populated using column names as keys and their values as the corresponding element values.

**Parameters**

- `a: NullStringMap`

**Returns void**

### scanStruct

```ts
scanStruct(a): void
```

ScanStruct populates the current row of data into a struct. The struct must be given as a pointer.

ScanStruct associates struct fields with DB table columns through a field mapping function. It populates a struct field with the data of its associated column. Note that only exported struct fields will be populated.

By default, DefaultFieldMapFunc() is used to map struct fields to table columns. This function separates each word in a field name with a underscore and turns every letter into lower case. For example, "LastName" is mapped to "last_name", "MyID" is mapped to "my_id", and so on. To change the default behavior, set DB.FieldMapper with your custom mapping function. You may also set Query.FieldMapper to change the behavior for particular queries.

**Parameters**

- `a: {}`

**Returns void**
