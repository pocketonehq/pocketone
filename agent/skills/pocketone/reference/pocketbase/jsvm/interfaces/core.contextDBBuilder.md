Source: https://pocketbase.io/jsvm/interfaces/core.contextDBBuilder.html

# Interface contextDBBuilder

contextDBBuilder is a [dbx.Builder] wrapper that associates its given context by default to all builder query operations.

Note that this is intended to be used as a lighter version of dbx.DB.WithContext() as the only thing it copies is the pointer to the existing Builder value and the context is attached lazily with each new user created query.

**Hierarchy**

- [_sVECIRq](https://pocketbase.io/jsvm/types/core._sVECIRq.html)

  - contextDBBuilder

## Methods

### addColumn

```ts
addColumn(table, col, typ): Query
```

AddColumn implements the [dbx.Builder.AddColumn] interface method.

**Parameters**

- `table: string`
- `col: string`
- `typ: string`

**Returns Query**

### addForeignKey

```ts
addForeignKey(table, name, cols, refCols, refTable, ...options): Query
```

AddForeignKey implements the [dbx.Builder.AddForeignKey] interface method.

**Parameters**

- `table: string`
- `name: string`
- `cols: string[]`
- `refCols: string[]`
- `refTable: string`
- `Rest ...options: string[]`

**Returns Query**

### addPrimaryKey

```ts
addPrimaryKey(table, name, ...cols): Query
```

AddPrimaryKey implements the [dbx.Builder.AddPrimaryKey] interface method.

**Parameters**

- `table: string`
- `name: string`
- `Rest ...cols: string[]`

**Returns Query**

### alterColumn

```ts
alterColumn(table, col, typ): Query
```

AlterColumn implements the [dbx.Builder.AlterColumn] interface method.

**Parameters**

- `table: string`
- `col: string`
- `typ: string`

**Returns Query**

### createIndex

```ts
createIndex(table, name, ...cols): Query
```

CreateIndex implements the [dbx.Builder.CreateIndex] interface method.

**Parameters**

- `table: string`
- `name: string`
- `Rest ...cols: string[]`

**Returns Query**

### createTable

```ts
createTable(table, cols, ...options): Query
```

CreateTable implements the [dbx.Builder.CreateTable] interface method.

**Parameters**

- `table: string`
- `cols: _TygojaDict`
- `Rest ...options: string[]`

**Returns Query**

### createUniqueIndex

```ts
createUniqueIndex(table, name, ...cols): Query
```

CreateUniqueIndex implements the [dbx.Builder.CreateUniqueIndex] interface method.

**Parameters**

- `table: string`
- `name: string`
- `Rest ...cols: string[]`

**Returns Query**

### delete

```ts
delete(table, where): Query
```

Delete implements the [dbx.Builder.Delete] interface method.

**Parameters**

- `table: string`
- `where: Expression`

**Returns Query**

### dropColumn

```ts
dropColumn(table, col): Query
```

DropColumn implements the [dbx.Builder.DropColumn] interface method.

**Parameters**

- `table: string`
- `col: string`

**Returns Query**

### dropForeignKey

```ts
dropForeignKey(table, name): Query
```

DropForeignKey implements the [dbx.Builder.DropForeignKey] interface method.

**Parameters**

- `table: string`
- `name: string`

**Returns Query**

### dropIndex

```ts
dropIndex(table, name): Query
```

DropIndex implements the [dbx.Builder.DropIndex] interface method.

**Parameters**

- `table: string`
- `name: string`

**Returns Query**

### dropPrimaryKey

```ts
dropPrimaryKey(table, name): Query
```

DropPrimaryKey implements the [dbx.Builder.DropPrimaryKey] interface method.

**Parameters**

- `table: string`
- `name: string`

**Returns Query**

### dropTable

```ts
dropTable(table): Query
```

DropTable implements the [dbx.Builder.DropTable] interface method.

**Parameters**

- `table: string`

**Returns Query**

### generatePlaceholder

```ts
generatePlaceholder(_arg0): string
```

GeneratePlaceholder generates an anonymous parameter placeholder with the given parameter ID.

**Parameters**

- `_arg0: number`

**Returns string**

### insert

```ts
insert(table, cols): Query
```

Insert implements the [dbx.Builder.Insert] interface method.

**Parameters**

- `table: string`
- `cols: Params`

**Returns Query**

### model

```ts
model(data): ModelQuery
```

Model implements the [dbx.Builder.Model] interface method.

**Parameters**

- `data: any`

**Returns ModelQuery**

### newQuery

```ts
newQuery(str): Query
```

NewQuery implements the [dbx.Builder.NewQuery] interface method.

**Parameters**

- `str: string`

**Returns Query**

### queryBuilder

```ts
queryBuilder(): QueryBuilder
```

QueryBuilder returns the query builder supporting the current DB.

**Returns QueryBuilder**

### quote

```ts
quote(_arg0): string
```

Quote quotes a string so that it can be embedded in a SQL statement as a string value.

**Parameters**

- `_arg0: string`

**Returns string**

### quoteSimpleColumnName

```ts
quoteSimpleColumnName(_arg0): string
```

QuoteSimpleColumnName quotes a simple column name. A simple column name does not contain any table prefix.

**Parameters**

- `_arg0: string`

**Returns string**

### quoteSimpleTableName

```ts
quoteSimpleTableName(_arg0): string
```

QuoteSimpleTableName quotes a simple table name. A simple table name does not contain any schema prefix.

**Parameters**

- `_arg0: string`

**Returns string**

### renameColumn

```ts
renameColumn(table, oldName, newName): Query
```

RenameColumn implements the [dbx.Builder.RenameColumn] interface method.

**Parameters**

- `table: string`
- `oldName: string`
- `newName: string`

**Returns Query**

### renameTable

```ts
renameTable(oldName, newName): Query
```

RenameTable implements the [dbx.Builder.RenameTable] interface method.

**Parameters**

- `oldName: string`
- `newName: string`

**Returns Query**

### select

```ts
select(...cols): SelectQuery
```

Select implements the [dbx.Builder.Select] interface method.

**Parameters**

- `Rest ...cols: string[]`

**Returns SelectQuery**

### truncateTable

```ts
truncateTable(table): Query
```

TruncateTable implements the [dbx.Builder.TruncateTable] interface method.

**Parameters**

- `table: string`

**Returns Query**

### unwrap

```ts
unwrap(): Builder
```

Unwrap returns the underlying DB instance this builder is associated with (usually *dbx.DB or *dbx.Tx).

This could be useful when operating with nested/wrapped Builder implementations.

**Returns Builder**

### update

```ts
update(table, cols, where): Query
```

Update implements the [dbx.Builder.Update] interface method.

**Parameters**

- `table: string`
- `cols: Params`
- `where: Expression`

**Returns Query**

### upsert

```ts
upsert(table, cols, ...constraints): Query
```

Upsert implements the [dbx.Builder.Upsert] interface method.

**Parameters**

- `table: string`
- `cols: Params`
- `Rest ...constraints: string[]`

**Returns Query**
