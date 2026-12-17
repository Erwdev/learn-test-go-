package main

type Dictionary map[string]string
type DictionaryErr string

var (
	ErrNotFound = DictionaryErr("could not find words")
	ErrWordExists = DictionaryErr("cannot add word already exist")
	ErrWordDoesNotExist =DictionaryErr("cannot perform op on word cause not exist")
)

func (e DictionaryErr) Error() string{
	return string(e)
}//since this satisfy error interface 

func (d Dictionary) Search(word string) (string, error) {
	definition, ok := d[word]
	if !ok {
		return "", ErrNotFound
	}
	return definition, nil //since search is just read pass by value
}

//we can modify without adding pointer to the receiver since in golang no real reference pass just copy but only the header
func (d Dictionary) Add(word, definition string) error {
	_,err := d.Search(word)

	switch err{
		case ErrNotFound:
			d[word] = definition//unique
		case nil://nil cause found no err
			return ErrWordExists
		default:
			return err
	}
	return nil
}

func (d Dictionary) Update(word, definition string)error{
	_, err := d.Search(word)
	//kalo g nemu keynya dia bakalan err 
	switch err {
		case ErrNotFound:
			return ErrWordDoesNotExist
		case nil://no error and found key 
			d[word] = definition
		default:
			return err
	}
	return nil 
	
}

func (d Dictionary) Delete(word string) error{
	_, err := d.Search(word)
	
	switch err{
	case ErrNotFound:
		return ErrWordDoesNotExist
	case nil://found keyword
		delete(d, word)//built in delete for maps just supply the map and second the key 
	default:
		return err
	}
	return nil 
}

//never do this
// var m map[string]string
// this will create a nil map like empty map without reading same as nil slice can cause runtime panic when accessing or mutating
// do this
// var dictionary = map[string][string]
// or
// var dictionary = make(map[string]string)
//also map is not concurrent safe no implementation for safemap


//about error there is sentinel error package level once declared and reused
// this is using Err prefix 
// HOWEVER SENTINEL ERROR ARE BAD 
// source and runtime coupling 