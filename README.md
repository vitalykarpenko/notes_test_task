# notes_test_task

## Get all notes
`curl -X GET http://127.0.0.1:8899/notes | jq .`

## Create first note
`curl -X POST http://127.0.0.1:8899/notes -d '{"id": "1", "text": "some test text 1"}' | jq .`

## Get single notes
`curl -X GET http://127.0.0.1:8899/notes/1 | jq .`

## Create second note
`curl -X POST http://127.0.0.1:8899/notes -d '{"id": "2", "text": "some test 2"}' | jq .`

## Edit note
`curl -X PUT http://127.0.0.1:8899/notes/1 -d '{"1d": "1", "text": "UPDATED  text 1"}' | jq .'`

## Delete note
`curl -X DELETE http://127.0.0.1:8899/notes/1`
