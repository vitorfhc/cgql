package cmd

// HTTPQL is a custom scalar type for Caido's HTTPQL filter expressions.
// The hasura/go-graphql-client library uses reflect.Type.Name() for non-primitive
// types, so this maps to GraphQL type "HTTPQL".
type HTTPQL string
