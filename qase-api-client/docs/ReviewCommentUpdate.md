# ReviewCommentUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Content** | Pointer to **string** | Comment text in Markdown. Omit to leave the content unchanged. | [optional] 
**Attachments** | Pointer to **[]string** | Hashes of files uploaded earlier to the same project with the attachment API (see &#x60;POST /attachment/{code}&#x60;). When provided, replaces the current attachment list; an empty array removes all attachments. Omit to leave attachments unchanged. | [optional] 

## Methods

### NewReviewCommentUpdate

`func NewReviewCommentUpdate() *ReviewCommentUpdate`

NewReviewCommentUpdate instantiates a new ReviewCommentUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReviewCommentUpdateWithDefaults

`func NewReviewCommentUpdateWithDefaults() *ReviewCommentUpdate`

NewReviewCommentUpdateWithDefaults instantiates a new ReviewCommentUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContent

`func (o *ReviewCommentUpdate) GetContent() string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *ReviewCommentUpdate) GetContentOk() (*string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *ReviewCommentUpdate) SetContent(v string)`

SetContent sets Content field to given value.

### HasContent

`func (o *ReviewCommentUpdate) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetAttachments

`func (o *ReviewCommentUpdate) GetAttachments() []string`

GetAttachments returns the Attachments field if non-nil, zero value otherwise.

### GetAttachmentsOk

`func (o *ReviewCommentUpdate) GetAttachmentsOk() (*[]string, bool)`

GetAttachmentsOk returns a tuple with the Attachments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttachments

`func (o *ReviewCommentUpdate) SetAttachments(v []string)`

SetAttachments sets Attachments field to given value.

### HasAttachments

`func (o *ReviewCommentUpdate) HasAttachments() bool`

HasAttachments returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


