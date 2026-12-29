# ReviewCommentResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | Pointer to **bool** |  | [optional] 
**Result** | Pointer to [**ReviewComment**](ReviewComment.md) |  | [optional] 

## Methods

### NewReviewCommentResponse

`func NewReviewCommentResponse() *ReviewCommentResponse`

NewReviewCommentResponse instantiates a new ReviewCommentResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReviewCommentResponseWithDefaults

`func NewReviewCommentResponseWithDefaults() *ReviewCommentResponse`

NewReviewCommentResponseWithDefaults instantiates a new ReviewCommentResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *ReviewCommentResponse) GetStatus() bool`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ReviewCommentResponse) GetStatusOk() (*bool, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ReviewCommentResponse) SetStatus(v bool)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ReviewCommentResponse) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetResult

`func (o *ReviewCommentResponse) GetResult() ReviewComment`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *ReviewCommentResponse) GetResultOk() (*ReviewComment, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *ReviewCommentResponse) SetResult(v ReviewComment)`

SetResult sets Result field to given value.

### HasResult

`func (o *ReviewCommentResponse) HasResult() bool`

HasResult returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


